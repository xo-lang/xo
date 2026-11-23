// xomlx.cpp: see xomlx.h. All MLX work, and every read of the handle
// tables, runs on one worker thread (see Worker).
extern "C" {
#include "xomlx.h"
}

#include <algorithm>
#include <atomic>
#include <chrono>
#include <cstdlib>
#include <condition_variable>
#include <functional>
#include <limits>
#include <mutex>
#include <optional>
#include <string>
#include <thread>
#include <unordered_map>
#include <vector>

#include <pthread.h>
#include <pthread/qos.h>

#include <mlx/mlx.h>
#include <mlx/compile.h>
#include <mlx/version.h>

namespace mx = mlx::core;

namespace {

struct Entry {
  mx::array a;
  std::optional<mx::array> host; // the float32 copy xm_to_f32 hands out
  // A quantized weight (MLX's affine scheme): a is the packed values.
  std::optional<mx::array> scales;
  std::optional<mx::array> biases;
  int group = 0;
  int bits = 0;
};

// Touched on the worker thread only.
std::unordered_map<int64_t, Entry> arrays;
std::vector<std::vector<int64_t>> scopes;
int64_t next_id = 1;

std::mutex err_mu;
std::string last_err;

void set_err(const std::string &s) {
  std::lock_guard<std::mutex> g(err_mu);
  if (last_err.empty()) last_err = s;
}

inline void relax() {
#if defined(__aarch64__)
  __asm__ __volatile__("yield");
#endif
}

// One thread that runs every MLX call, since MLX's streams belong to the
// thread that made them and Xo tasks (HTTP handlers, say) run on many.
// The handoff spins: a condition variable wake cost 15 to 18 us a call
// against about 0.5 us for the work of a graph-building call. The worker
// sleeps after a spell with no calls.
class Worker {
public:
  Worker() : th_([this] { run(); }) { th_.detach(); }
  void call(const std::function<void()> &f) {
    std::lock_guard<std::mutex> one(call_mu_);
    job_.store(&f);
    if (sleeping_.load()) {
      std::lock_guard<std::mutex> g(mu_);
      cv_.notify_one();
    }
    int spins = 0;
    while (job_.load() != nullptr) {
      if (++spins > 4000) {
        std::this_thread::yield();
      } else {
        relax();
      }
    }
  }

private:
  void run() {
    // Without this macOS may run the worker on an efficiency core.
    pthread_set_qos_class_self_np(QOS_CLASS_USER_INTERACTIVE, 0);
    int idle = 0;
    for (;;) {
      const std::function<void()> *j = job_.load();
      if (j != nullptr) {
        (*j)();
        job_.store(nullptr);
        idle = 0;
        continue;
      }
      if (++idle < 200000) {
        relax();
        continue;
      }
      std::unique_lock<std::mutex> g(mu_);
      sleeping_.store(true);
      cv_.wait(g, [this] { return job_.load() != nullptr; });
      sleeping_.store(false);
      idle = 0;
    }
  }
  std::mutex call_mu_;
  std::atomic<const std::function<void()> *> job_{nullptr};
  std::atomic<bool> sleeping_{false};
  std::mutex mu_;
  std::condition_variable cv_;
  std::thread th_;
};

Worker &worker() {
  static Worker *w = new Worker();
  return *w;
}

struct NoArray {};

std::atomic<int64_t> st_calls{0}, st_ns{0}, st_eval_ns{0};

int64_t now_ns() {
  return std::chrono::duration_cast<std::chrono::nanoseconds>(
             std::chrono::steady_clock::now().time_since_epoch())
      .count();
}

// Runs f on the MLX thread; false when it throws (the text kept, unless
// it only met a 0 handle, whose cause was recorded earlier).
bool guarded(const std::function<void()> &f) {
  bool ok = true;
  auto body = [&] {
    try {
      f();
    } catch (const NoArray &) {
      ok = false;
    } catch (const std::exception &e) {
      set_err(e.what());
      ok = false;
    } catch (...) {
      set_err("xomlx: unknown C++ exception");
      ok = false;
    }
  };
  // XOMLX_DIRECT=1 runs f on the caller's thread under a lock instead
  // of on the worker: only for a program that makes every call from one
  // thread (another thread gets "There is no Stream ... in current
  // thread" from MLX).
  static const bool direct = getenv("XOMLX_DIRECT") != nullptr;
  // MLX keeps freed buffers for reuse, by default without a useful
  // bound: a server reached 10 GB resident on a 2.6 GB model. Cap it
  // (XOMLX_CACHE_MB, 1024 by default).
  static std::once_flag cap;
  std::call_once(cap, [] {
    const char *e = getenv("XOMLX_CACHE_MB");
    size_t mb = e ? (size_t)atoll(e) : 1024;
    mx::set_cache_limit(mb << 20);
  });
  int64_t t0 = now_ns();
  if (direct) {
    static std::mutex mu;
    std::lock_guard<std::mutex> g(mu);
    body();
  } else {
    worker().call(body);
  }
  st_calls++;
  st_ns += now_ns() - t0;
  return ok;
}

// Worker thread only.
mx::array &arr(int64_t h) {
  auto it = arrays.find(h);
  if (it == arrays.end()) {
    if (h != 0) set_err("xomlx: handle " + std::to_string(h) + " is not a live array");
    throw NoArray{};
  }
  return it->second.a;
}

Entry &ent(int64_t h) {
  auto it = arrays.find(h);
  if (it == arrays.end()) {
    if (h != 0) set_err("xomlx: handle " + std::to_string(h) + " is not a live array");
    throw NoArray{};
  }
  return it->second;
}

mx::array scalar(double v, const mx::array &like) {
  return mx::array((float)v, like.dtype());
}

mx::array gelu_of(const mx::array &x) {
  auto inner = mx::add(x, mx::multiply(scalar(0.044715, x), mx::power(x, scalar(3.0, x))));
  auto t = mx::tanh(mx::multiply(scalar(0.7978845608028654, x), inner));
  return mx::multiply(mx::multiply(scalar(0.5, x), x), mx::add(scalar(1.0, x), t));
}

// Compiled once (MLX fuses the element-wise ops into one kernel), as
// mlx-lm's geglu is.
using Compiled = std::function<std::vector<mx::array>(const std::vector<mx::array> &)>;

Compiled &gelu_fn() {
  static Compiled f = mx::compile(
      +[](const std::vector<mx::array> &in) { return std::vector<mx::array>{gelu_of(in[0])}; }, true);
  return f;
}

Compiled &geglu_fn() {
  static Compiled f = mx::compile(
      +[](const std::vector<mx::array> &in) {
        return std::vector<mx::array>{mx::multiply(gelu_of(in[0]), in[1])};
      },
      true);
  return f;
}

// The frequency table of xm_rope_partial, made once a setting.
mx::array &rope_freqs(int dims, int rotated, double base) {
  static std::unordered_map<std::string, mx::array> made;
  std::string key = std::to_string(dims) + "/" + std::to_string(rotated) + "/" + std::to_string(base);
  auto it = made.find(key);
  if (it == made.end()) {
    auto exps = mx::divide(mx::arange(0.0, (double)rotated, 2.0, mx::float32),
                           mx::array((float)dims));
    auto freqs = mx::concatenate(
        {mx::power(mx::array((float)base), exps),
         mx::full(mx::Shape{(dims - rotated) / 2},
                  mx::array(std::numeric_limits<float>::infinity()), mx::float32)});
    freqs.eval();
    it = made.emplace(key, freqs).first;
  }
  return it->second;
}

int64_t put(mx::array a) {
  int64_t id = next_id++;
  arrays.emplace(id, Entry{std::move(a), std::nullopt, std::nullopt, std::nullopt, 0, 0});
  if (!scopes.empty()) scopes.back().push_back(id);
  return id;
}

int64_t make(const std::function<mx::array()> &f) {
  int64_t out = 0;
  if (!guarded([&] { out = put(f()); })) return 0;
  return out;
}

} // namespace

extern "C" {

const char *xm_version(void) { return mx::version(); }

const char *xm_device(void) {
  static std::string s;
  guarded([&] { s = mx::default_device() == mx::Device::gpu ? "gpu" : "cpu"; });
  return s.c_str();
}

const char *xm_last_error(void) {
  static thread_local std::string copy;
  std::lock_guard<std::mutex> g(err_mu);
  copy = last_err;
  return copy.c_str();
}

void xm_clear_error(void) {
  std::lock_guard<std::mutex> g(err_mu);
  last_err.clear();
}

int64_t xm_live(void) {
  int64_t n = 0;
  guarded([&] { n = (int64_t)arrays.size(); });
  return n;
}

// Bytes of tensors MLX reads in place, and bytes it copied (xm_stat 5, 6).
static std::atomic<int64_t> st_in_place{0}, st_copied{0};

int64_t xm_stat(int64_t which, int64_t reset) {
  if (which == 5) return st_in_place.load();
  if (which == 6) return st_copied.load();
  int64_t v = which == 0 ? st_calls.load() : which == 1 ? st_ns.load() : st_eval_ns.load();
  if (which == 3) v = (int64_t)mx::get_peak_memory();
  if (which == 4) v = (int64_t)mx::get_active_memory();
  if (reset) {
    st_calls = 0;
    st_ns = 0;
    st_eval_ns = 0;
  }
  return v;
}

void xm_scope_begin(void) {
  guarded([&] { scopes.emplace_back(); });
}

void xm_scope_end(void) {
  guarded([&] {
    if (scopes.empty()) return;
    for (int64_t id : scopes.back()) arrays.erase(id);
    scopes.pop_back();
  });
}

int64_t xm_scope_pass(int64_t a) {
  guarded([&] {
    if (scopes.empty()) return;
    std::vector<int64_t> ids = std::move(scopes.back());
    scopes.pop_back();
    bool mine = false;
    for (int64_t id : ids) {
      if (id == a) {
        mine = true;
      } else {
        arrays.erase(id);
      }
    }
    if (mine && !scopes.empty()) scopes.back().push_back(a);
  });
  return a;
}

int64_t xm_keep(int64_t a) {
  guarded([&] {
    for (auto &s : scopes) s.erase(std::remove(s.begin(), s.end(), a), s.end());
  });
  return a;
}

void xm_free(int64_t a) {
  guarded([&] {
    arrays.erase(a);
    for (auto &s : scopes) s.erase(std::remove(s.begin(), s.end(), a), s.end());
  });
}

int64_t xm_from_f32(const float *data, int64_t count, int64_t rows, int64_t cols) {
  if (rows < 0 || cols < 0 || count != rows * cols) {
    set_err("xm_from_f32: " + std::to_string(count) + " values for " +
            std::to_string(rows) + "x" + std::to_string(cols) + " float32");
    return 0;
  }
  return make([&] {
    return mx::array(data, mx::Shape{(int)rows, (int)cols}, mx::float32);
  });
}

int64_t xm_from_i32(const int32_t *data, int64_t count) {
  return make([&] {
    return mx::array(data, mx::Shape{1, (int)count}, mx::int32);
  });
}

int64_t xm_random_normal(int64_t rows, int64_t cols, int64_t seed) {
  return make([&] {
    return mx::random::normal(mx::Shape{(int)rows, (int)cols}, mx::float32, 0.0f, 1.0f,
                              mx::random::key((uint64_t)seed));
  });
}

void xm_fail(const char *msg) { set_err(msg); }

// A safetensors dtype name as MLX's, or throws.
mx::Dtype dtype_of(const std::string &name) {
  if (name == "F32") return mx::float32;
  if (name == "F16") return mx::float16;
  if (name == "BF16") return mx::bfloat16;
  if (name == "F64") return mx::float64;
  if (name == "U8") return mx::uint8;
  if (name == "I8") return mx::int8;
  if (name == "U16") return mx::uint16;
  if (name == "I16") return mx::int16;
  if (name == "U32") return mx::uint32;
  if (name == "I32") return mx::int32;
  if (name == "U64") return mx::uint64;
  if (name == "I64") return mx::int64;
  if (name == "BOOL") return mx::bool_;
  throw std::runtime_error("xm_from_tensor: dtype " + name);
}

// 1 unless XOMLX_COPY is set: whether the loader hands tensors in place.
int64_t xm_in_place(void) { return getenv("XOMLX_COPY") ? 0 : 1; }

int64_t xm_from_tensor(const unsigned char *data, int64_t n, const char *dtype, int64_t ndim,
                       int64_t d0, int64_t d1, int64_t d2, int64_t d3, int64_t in_place) {
  std::string name(dtype);
  return make([&] {
    if (ndim < 0 || ndim > 4) throw std::runtime_error("xm_from_tensor: ndim must be 0 to 4");
    mx::Dtype t = dtype_of(name);
    int64_t d[4] = {d0, d1, d2, d3};
    mx::Shape shape;
    int64_t count = 1;
    for (int i = 0; i < ndim; i++) {
      shape.push_back((int)d[i]);
      count *= d[i];
    }
    if (count * (int64_t)t.size() != n)
      throw std::runtime_error("xm_from_tensor: " + std::to_string(n) + " bytes for " +
                               std::to_string(count) + " " + name + " values");
    // In place only at an address aligned for the element type (and for
    // XOMLX_ALIGN bytes when set): a tensor in a safetensors file starts
    // wherever the one before ended.
    static const size_t want = getenv("XOMLX_ALIGN") ? (size_t)atoll(getenv("XOMLX_ALIGN")) : 1;
    size_t al = std::max(want, (size_t)t.size());
    if (in_place && (uintptr_t)data % al == 0) {
      // MLX's no-copy constructor: the array reads the caller's memory
      // (a mapped file), which the caller keeps alive; nothing to free.
      st_in_place += n;
      return mx::array((void *)data, shape, t, [](void *) {});
    }
    st_copied += n;
    // The bytes are copied here (MLX owns its buffers); then seen as t.
    auto raw = mx::array(data, mx::Shape{(int)n}, mx::uint8);
    auto typed = t.size() == 1 ? mx::astype(raw, t) : mx::view(raw, t);
    auto out = mx::reshape(typed, shape);
    out.eval();
    return out;
  });
}

int64_t xm_quantized(int64_t w, int64_t scales, int64_t biases, int64_t group, int64_t bits) {
  guarded([&] {
    Entry &e = ent(w);
    e.scales = arr(scales);
    if (biases != 0) e.biases = arr(biases);
    e.group = (int)group;
    e.bits = (int)bits;
    arrays.erase(scales);
    if (biases != 0) arrays.erase(biases);
    for (auto &sc : scopes) {
      sc.erase(std::remove(sc.begin(), sc.end(), scales), sc.end());
      sc.erase(std::remove(sc.begin(), sc.end(), biases), sc.end());
    }
  });
  return w;
}

int64_t xm_matmul(int64_t a, int64_t b) {
  return make([&] { return mx::matmul(arr(a), arr(b)); });
}

int64_t xm_add(int64_t a, int64_t b) {
  return make([&] { return mx::add(arr(a), arr(b)); });
}

int64_t xm_mul(int64_t a, int64_t b) {
  return make([&] { return mx::multiply(arr(a), arr(b)); });
}

int64_t xm_sum(int64_t a) {
  return make([&] { return mx::sum(arr(a)); });
}

int64_t xm_silu(int64_t a) {
  return make([&] { return mx::multiply(arr(a), mx::sigmoid(arr(a))); });
}

int64_t xm_f32(int64_t a) {
  return make([&] { return mx::astype(arr(a), mx::float32); });
}

int64_t xm_linear(int64_t x, int64_t w) {
  return make([&] {
    Entry &e = ent(w);
    if (e.scales)
      return mx::quantized_matmul(arr(x), e.a, *e.scales, e.biases, true, e.group, e.bits);
    return mx::matmul(arr(x), mx::swapaxes(e.a, -1, -2));
  });
}

int64_t xm_rms_norm_plain(int64_t x, double eps) {
  return make([&] { return mx::fast::rms_norm(arr(x), std::nullopt, (float)eps); });
}

int64_t xm_gelu(int64_t a) {
  return make([&] { return gelu_fn()({arr(a)})[0]; });
}

int64_t xm_geglu(int64_t gate, int64_t x) {
  return make([&] { return geglu_fn()({arr(gate), arr(x)})[0]; });
}

int64_t xm_scale(int64_t a, double f) {
  return make([&] { return mx::multiply(arr(a), scalar(f, arr(a))); });
}

int64_t xm_take_axis(int64_t a, int64_t index, int64_t axis) {
  return make([&] { return mx::take(arr(a), (int)index, (int)axis); });
}

int64_t xm_rope_partial(int64_t x, int64_t dims, int64_t rotated, double base, int64_t offset) {
  return make([&] {
    if (rotated > dims || rotated < 0) throw std::runtime_error("xm_rope_partial: rotated out of range");
    auto &freqs = rope_freqs((int)dims, (int)rotated, base);
    return mx::fast::rope(arr(x), (int)dims, false, std::nullopt, 1.0f, (int)offset, freqs);
  });
}

int64_t xm_rms_norm(int64_t x, int64_t w, double eps) {
  return make([&] { return mx::fast::rms_norm(arr(x), arr(w), (float)eps); });
}

int64_t xm_take_rows(int64_t table, int64_t ids) {
  return make([&] {
    Entry &e = ent(table);
    auto &i = arr(ids);
    if (e.scales) {
      std::optional<mx::array> b;
      if (e.biases) b = mx::take(*e.biases, i, 0);
      return mx::dequantize(mx::take(e.a, i, 0), mx::take(*e.scales, i, 0), b, e.group, e.bits);
    }
    return mx::take(e.a, i, 0);
  });
}

int64_t xm_reshape(int64_t a, int64_t ndim, int64_t d0, int64_t d1, int64_t d2, int64_t d3) {
  return make([&] {
    if (ndim < 1 || ndim > 4) throw std::runtime_error("xm_reshape: ndim must be 1 to 4");
    int64_t d[4] = {d0, d1, d2, d3};
    mx::Shape s;
    for (int i = 0; i < ndim; i++) s.push_back((int)d[i]);
    return mx::reshape(arr(a), s);
  });
}

int64_t xm_swapaxes(int64_t a, int64_t i, int64_t j) {
  return make([&] { return mx::swapaxes(arr(a), (int)i, (int)j); });
}

int64_t xm_concat(int64_t a, int64_t b, int64_t axis) {
  return make([&] { return mx::concatenate({arr(a), arr(b)}, (int)axis); });
}

int64_t xm_rope(int64_t x, int64_t dims, double base, int64_t offset) {
  return make([&] {
    return mx::fast::rope(arr(x), (int)dims, false, (float)base, 1.0f, (int)offset);
  });
}

int64_t xm_attention(int64_t q, int64_t k, int64_t v, double scale, int64_t causal, int64_t window) {
  return make([&] {
    auto &Q = arr(q);
    auto &K = arr(k);
    auto &V = arr(v);
    int l = Q.shape(2);
    int s = K.shape(2);
    if (window > 0 && s > window) {
      if (l == 1) {
        mx::Shape start{0, 0, s - (int)window, 0};
        return mx::fast::scaled_dot_product_attention(
            Q, mx::slice(K, start, K.shape()), mx::slice(V, start, V.shape()), (float)scale, "");
      }
      // Query i (at position s - l + i) sees key j when j <= its
      // position and within the window before it.
      auto rows = mx::reshape(mx::arange(s - l, s), mx::Shape{l, 1});
      auto cols = mx::reshape(mx::arange(0, s), mx::Shape{1, s});
      auto mask = mx::logical_and(
          mx::greater_equal(rows, cols),
          mx::less(rows, mx::add(cols, mx::array((int)window))));
      return mx::fast::scaled_dot_product_attention(Q, K, V, (float)scale, "array", mask);
    }
    return mx::fast::scaled_dot_product_attention(Q, K, V, (float)scale,
                                                  (causal && l > 1) ? "causal" : "");
  });
}

int64_t xm_prefix(int64_t a, int64_t axis, int64_t n) {
  return make([&] {
    auto &x = arr(a);
    if (axis < 0 || axis >= (int64_t)x.ndim() || n < 0 || n > x.shape((int)axis))
      throw std::runtime_error("xm_prefix: axis or length out of range");
    mx::Shape start(x.ndim(), 0);
    mx::Shape stop = x.shape();
    stop[(int)axis] = (int)n;
    return mx::slice(x, start, stop);
  });
}

int64_t xm_last_pos(int64_t x) {
  return make([&] {
    auto &a = arr(x);
    if (a.ndim() != 3) throw std::runtime_error("xm_last_pos: needs 3 axes");
    int l = a.shape(1);
    return mx::slice(a, mx::Shape{0, l - 1, 0}, mx::Shape{a.shape(0), l, a.shape(2)});
  });
}

int64_t xm_ndim(int64_t a) {
  int64_t n = -1;
  guarded([&] { n = (int64_t)arr(a).ndim(); });
  return n;
}

int64_t xm_dim(int64_t a, int64_t i) {
  int64_t n = -1;
  guarded([&] {
    auto &x = arr(a);
    if (i >= 0 && i < (int64_t)x.ndim()) n = x.shape((int)i);
  });
  return n;
}

int64_t xm_eval(int64_t a) {
  return guarded([&] { arr(a).eval(); }) ? 0 : -1;
}

int64_t xm_argmax(int64_t a) {
  int64_t out = -1;
  int64_t t0 = now_ns();
  guarded([&] { out = (int64_t)mx::argmax(arr(a)).item<uint32_t>(); });
  st_eval_ns += now_ns() - t0;
  return out;
}

int64_t xm_nocopy_probe(const unsigned char *data, int64_t n) {
  int64_t out = -1;
  guarded([&] {
    auto a = mx::array((void *)data, mx::Shape{(int)n}, mx::uint8, [](void *) {});
    bool in_place = a.data<unsigned char>() == data;
    auto s = mx::sum(mx::astype(a, mx::uint32));
    s.eval();
    out = (int64_t)s.item<uint32_t>() + (in_place ? ((int64_t)1 << 40) : 0);
  });
  return out;
}

double xm_item(int64_t a) {
  double v = 0;
  guarded([&] { v = mx::astype(arr(a), mx::float32).item<float>(); });
  return v;
}

xm_bytes xm_to_f32(int64_t a) {
  xm_bytes out{nullptr, 0};
  guarded([&] {
    auto it = arrays.find(a);
    if (it == arrays.end()) throw NoArray{};
    it->second.host = mx::contiguous(mx::astype(it->second.a, mx::float32));
    it->second.host->eval();
    out.p = it->second.host->data<float>();
    out.n = (int64_t)it->second.host->size() * 4;
  });
  return out;
}

} // extern "C"
