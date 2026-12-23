package progen

import (
	"fmt"
	"math/rand"
	"strings"
)

// Tasks returns a program of tasks, scopes, channels, selects and mutexes
// and what it must print. Every scenario has one outcome however its tasks
// interleave (core 7): sums over what arrives, results awaited by handle,
// one failing task beside tasks that only wait. Values of several types
// (heap strings, lists, enums, nested options, closures) cross the
// channels, and every task holds some of its own over its waits, so a
// value released twice or never, a wakeup lost, or a cancelled task's
// deferred code left out changes the output, hangs or fails the leak check.
func Tasks(seed int64) (files map[string]string, want string) {
	g := &tasks{r: rand.New(rand.NewSource(seed*7019 + 11))}
	return map[string]string{"xo.mod": "module example.com/tasks\n", "main.xo": g.program(seed)}, g.out.String()
}

const taskTypes = `use std/task

enum Bad {
  Code(n: Int)
} derive Display

struct Msg {
  id: Int
  name: Str
  data: List[Int]
}

enum Ev {
  Nil
  Num(n: Int)
  Text(s: Str, xs: List[Str])
}

struct Req {
  x: Int
  note: Str
  reply: Chan[Int]
}

fn mk_int(i: Int) -> Int { i }
fn dg_int(v: Int) -> Int { v }

fn mk_str(i: Int) -> Str { "m${i}" + "ab".repeat(i % 23) }
fn dg_str(v: Str) -> Int { v.len() }

fn mk_msg(i: Int) -> Msg {
  var d: List[Int] = []
  for k in 0..i % 5 {
    d.push(i + k)
  }
  Msg{id: i, name: "name-${i}", data: d}
}
fn dg_msg(v: Msg) -> Int { v.data.fold(v.id * 31 + v.name.len(), fn(h, x) { h.wrapping_mul(7).wrapping_add(x) }) }

fn mk_opt(i: Int) -> Int? { if i % 3 == 0 { None } else { Some(i) } }
fn dg_opt(v: Int?) -> Int { v ?? -7 }

fn mk_ev(i: Int) -> Ev {
  match i % 3 {
    0 => Ev.Nil
    1 => Ev.Num(n: i)
    _ => Ev.Text(s: "t${i}", xs: ["x${i}", "yy", "z".repeat(i % 11)])
  }
}
fn dg_ev(v: Ev) -> Int {
  match v {
    Nil => 5
    Num(n) => n * 3
    Text(s, xs) => xs.fold(s.len(), fn(h, x) { h * 3 + x.len() })
  }
}

fn mk_tup(i: Int) -> (Int, Str) { (i * 2, "u${i}") }
fn dg_tup(v: (Int, Str)) -> Int { v.0 ^ v.1.len() }

fn mk_fun(i: Int) -> fn() -> Int {
  let s = "f${i}"
  fn() { s.len() + i }
}
fn dg_fun(v: fn() -> Int) -> Int { v() }

fn pump[T](c: Chan[T], xs: List[T]) {
  for x in xs {
    c.send(x)
  }
}

fn init[T, fx: Effects](n: Int, f: fn(Int) -> T uses fx) -> List[T] uses fx {
  var out: List[T] = []
  for i in 0..n {
    out.push(f(i))
  }
  out
}

`

func taskDigits(i int64) int64 { return int64(len(fmt.Sprint(i))) }

// taskKind is a type that crosses channels: its values are made from an
// Int, and dg is the model of dg_NAME(mk_NAME(i)).
type taskKind struct {
	name, typ string
	dg        func(i int64) int64
}

var taskKinds = []taskKind{
	{"int", "Int", func(i int64) int64 { return i }},
	{"str", "Str", func(i int64) int64 { return 1 + taskDigits(i) + 2*(i%23) }},
	{"msg", "Msg", func(i int64) int64 {
		h := i*31 + 5 + taskDigits(i)
		for k := int64(0); k < i%5; k++ {
			h = h*7 + i + k
		}
		return h
	}},
	{"opt", "Int?", func(i int64) int64 {
		if i%3 == 0 {
			return -7
		}
		return i
	}},
	{"ev", "Ev", func(i int64) int64 {
		switch i % 3 {
		case 0:
			return 5
		case 1:
			return i * 3
		}
		return (((1+taskDigits(i))*3+1+taskDigits(i))*3+2)*3 + i%11
	}},
	{"tup", "(Int, Str)", func(i int64) int64 { return i*2 ^ (1 + taskDigits(i)) }},
	{"fun", "fn() -> Int", func(i int64) int64 { return 1 + taskDigits(i) + i }},
}

type tasks struct {
	r     *rand.Rand
	funs  strings.Builder
	out   strings.Builder
	works []func(int64) int64
}

func (g *tasks) one(n int) bool    { return g.r.Intn(n) == 0 }
func (g *tasks) in(lo, hi int) int { return lo + g.r.Intn(hi-lo+1) }
func (g *tasks) kind() taskKind    { return taskKinds[g.r.Intn(len(taskKinds))] }

// work declares a pure function wN over Int and its model; some loop, so
// that a task is still running when others wait, wake or are cancelled.
func (g *tasks) work() {
	n := len(g.works)
	var ops []func(int64) int64
	var text []string
	for k := g.in(2, 5); k > 0; k-- {
		c := int64(g.in(1, 97))
		switch g.r.Intn(5) {
		case 0:
			text = append(text, fmt.Sprintf("y = y.wrapping_add(%d)", c))
			ops = append(ops, func(y int64) int64 { return y + c })
		case 1:
			text = append(text, fmt.Sprintf("y = y.wrapping_mul(%d)", c))
			ops = append(ops, func(y int64) int64 { return y * c })
		case 2:
			text = append(text, fmt.Sprintf("y = y ^ %d", c))
			ops = append(ops, func(y int64) int64 { return y ^ c })
		case 3:
			s := c%7 + 1
			text = append(text, fmt.Sprintf("y = y ^ (y >> %d)", s))
			ops = append(ops, func(y int64) int64 { return y ^ y>>s })
		case 4:
			text = append(text, fmt.Sprintf("if y & 1 == 0 {\n  y = y.wrapping_add(%d)\n}", c))
			ops = append(ops, func(y int64) int64 {
				if y&1 == 0 {
					return y + c
				}
				return y
			})
		}
	}
	times := 1
	if g.one(2) {
		times = g.in(2, 400)
	}
	fmt.Fprintf(&g.funs, "fn w%d(x: Int) -> Int {\n  var y = x\n  for _ in 0..%d {\n%s\n  }\n  y\n}\n\n", n, times, taskIndent(strings.Join(text, "\n"), 4))
	g.works = append(g.works, func(y int64) int64 {
		for range times {
			for _, op := range ops {
				y = op(y)
			}
		}
		return y
	})
}

func (g *tasks) w() (string, func(int64) int64) {
	n := g.r.Intn(len(g.works))
	return fmt.Sprintf("w%d", n), g.works[n]
}

func taskIndent(s string, n int) string {
	pad := strings.Repeat(" ", n)
	return pad + strings.ReplaceAll(s, "\n", "\n"+pad)
}

// spawn is one of the ways to start a foreground task in scope s.
func (g *tasks) spawn() string {
	switch g.r.Intn(12) {
	case 0:
		return "s.spawn_pinned"
	case 1, 2:
		return "s.group().spawn"
	}
	return "s.spawn"
}

// held is a line that makes a value a task keeps over its waits, and the
// expression that reads it at the end; its model is the second function.
func (g *tasks) held(v string) (decl, use string, model func(int64) int64) {
	switch g.r.Intn(3) {
	case 0:
		return "let own = [" + v + ", " + v + " + 1]", "own[0] + own.len()", func(x int64) int64 { return x + 2 }
	case 1:
		return "let own = mk_msg(" + v + ")", "own.name.len() + own.id", func(x int64) int64 { return 5 + taskDigits(x) + x }
	}
	return "let own = mk_str(" + v + ")", "own.len()", taskKinds[1].dg
}

// pipeline: producers, workers between two channels, one sum.
func (g *tasks) pipeline() (string, int64) {
	k, prod, per, work := g.kind(), g.in(1, 5), g.in(0, 60), g.in(1, 6)
	wt, w := g.w()
	own, use, held := g.held("p")
	pump := "        a.send(mk_" + k.name + "(p * " + fmt.Sprint(per) + " + i))\n"
	loop := fmt.Sprintf("      for i in 0..%d {\n%s      }\n", per, pump)
	if g.one(3) {
		loop = fmt.Sprintf("      pump(a, init(%d, fn(i) { mk_%s(p * %d + i) }))\n", per, k.name, per)
	}
	var sum int64
	for p := range int64(prod) {
		sum += held(p)
		for i := range int64(per) {
			sum += w(k.dg(p*int64(per) + i))
		}
	}
	return fmt.Sprintf(`  let a = Chan[%s].new(cap: %d)
  let b = Chan[Int].new(cap: %d)
  let left = Atomic[Int].new(%d)
  let live = Atomic[Int].new(%d)
  let kept = Atomic[Int].new(0)
  let sum = scope s {
    for p in 0..%d {
      %s(fn() {
        %s
  %s        kept.add(%s)
        if left.add(-1) == %s {
          a.close()
        }
      })
    }
    for _ in 0..%d {
      %s(fn() {
        for x in a {
          b.send(%s(dg_%s(x)))
        }
        if live.add(-1) == %s {
          b.close()
        }
      })
    }
    var t = 0
    for y in b {
      t = t.wrapping_add(y)
    }
    t
  }
  sum.wrapping_add(kept.get())
`, k.typ, g.in(0, 5), g.in(0, 5), prod, work, prod, g.spawn(), own, strings.ReplaceAll(loop, "\n    ", "\n      "), use, "0", work, g.spawn(), wt, k.name, "0"), sum
}

// selecting: a select loop over channels that close at different times.
func (g *tasks) selecting() (string, int64) {
	k, j := g.kind(), g.kind()
	n, m := g.in(0, 80), g.in(0, 80)
	wt, w := g.w()
	var sum int64
	for i := range int64(n) {
		sum += w(k.dg(i))
	}
	for i := range int64(m) {
		sum += j.dg(i + 3)
	}
	return fmt.Sprintf(`  let a = Chan[%s].new(cap: %d)
  let b = Chan[%s].new(cap: %d)
  let done = Chan[Str].new()
  scope s {
    %s(fn() {
      defer done.send("a")
      for i in 0..%d {
        a.send(mk_%s(i))
      }
    })
    %s(fn() {
      defer done.send("b")
      for i in 0..%d {
        b.send(mk_%s(i + 3))
      }
    })
    var t = 0
    var open = 2
    while open > 0 {
      select {
        x = a.recv() => match x {
          Some(v) => t = t.wrapping_add(%s(dg_%s(v)))
          None => t = -1
        }
        y = b.recv() => match y {
          Some(v) => t = t.wrapping_add(dg_%s(v))
          None => t = -1
        }
        z = done.recv() => match z {
          Some(v) => open -= v.len()
          None => t = -1
        }
      }
    }
    while let Some(v) = a.try_recv() {
      t = t.wrapping_add(%s(dg_%s(v)))
    }
    while let Some(v) = b.try_recv() {
      t = t.wrapping_add(dg_%s(v))
    }
    t
  }
`, k.typ, g.in(0, 4), j.typ, g.in(0, 4), g.spawn(), n, k.name, g.spawn(), m, j.name, wt, k.name, j.name, wt, k.name, j.name), sum
}

// awaits: handles awaited in another order than they were started.
func (g *tasks) awaits() (string, int64) {
	n, k := g.in(1, 120), g.kind()
	wt, w := g.w()
	step := []int{1, 7, 11, 13}[g.r.Intn(4)]
	for n%step == 0 && step > 1 {
		n++
	}
	var h int64
	for i := range n {
		at := int64(i * step % n)
		h = h*31 + k.dg(at) ^ w(at)
	}
	return fmt.Sprintf(`  scope s {
    let hs = init(%d, fn(i) {
      s.spawn(fn() {
        let v = mk_%s(i)
        (v, %s(i))
      })
    })
    var h = 0
    for i in 0..%d {
      let (v, x) = hs[i * %d %% %d].await
      h = h.wrapping_mul(31).wrapping_add(dg_%s(v)) ^ x
    }
    h
  }
`, n, k.name, wt, n, step, n, k.name), h
}

// locked: a mutex around a struct with a list and a map.
func (g *tasks) locked() (string, int64) {
	n, per := g.in(1, 12), g.in(1, 60)
	wt, w := g.w()
	var sum, names int64
	for i := range int64(n * per) {
		sum += w(i)
		names += taskKinds[1].dg(i)
	}
	return fmt.Sprintf(`  let m = Mutex.new((0, mk_msg(0), [""]))
  let reads = Atomic[Int].new(0)
  scope s {
    for t in 0..%d {
      %s(fn() {
        for i in 0..%d {
          let x = t * %d + i
          let text = mk_str(x)
          m.with(fn(var v) {
            v.0 = v.0.wrapping_add(%s(x))
            v.1.data.push(x)
            v.2.push(text)
          })
          if i %% %d == 0 {
            reads.add(m.with_read(fn(v) { if v.1.data.len() + 1 == v.2.len() { 0 } else { 1 } }))
          }
        }
      })
    }
  }
  let v = m.with_read(fn(v) { v })
  v.2.fold(v.0, fn(h, x) { h.wrapping_add(x.len()) }).wrapping_add(v.1.data.len()).wrapping_add(reads.get() * 1000003)
`, n, g.spawn(), per, per, wt, g.in(1, 7)), sum + names + int64(n*per)
}

// failing: one task fails (an error, or a fault) beside tasks that wait on
// channels nobody serves; each one's deferred code runs, and the scope
// gives the error.
func (g *tasks) failing() (string, int64) {
	n, k, id := g.in(0, 20), g.kind(), int64(g.in(3, 900))
	wt, _ := g.w()
	fault := g.one(2)
	fail := "return Err(Bad.Code(n: id))"
	if fault {
		fail = []string{`fault("code ${id}")`, "let xs = [id]\n          return Ok(xs[id])", "return Ok(id / (id - id))"}[g.r.Intn(3)]
	}
	waits := []string{
		"let v = never.recv()\n        kept.add(if v.is_some() { 1000 } else { 2000 })",
		"never.send(own0)\n        kept.add(1000)",
		"for v in never {\n          kept.add(dg_" + k.name + "(v))\n        }\n        kept.add(1000)",
		"select {\n          x = never.recv() => kept.add(if x.is_some() { 1000 } else { 2000 })\n          y = other.recv() => kept.add(y ?? 3000)\n        }",
		"scope q {\n          q.spawn(fn() {\n            defer ended.add(1)\n            began.add(1)\n            other.recv()\n          })\n          other.recv()\n        }",
	}
	wait := waits[g.r.Intn(len(waits))]
	body := "never"
	if strings.Contains(wait, "never.send") {
		body = "other" // a receive on never would take a task's value
	}
	var ready string
	if g.one(2) {
		ready = fmt.Sprintf("while began.get() < %d {\n          up.recv()\n        }\n        ", n)
	}
	res := fmt.Sprintf(`  let never = Chan[%s].new()
  let other = Chan[Int].new()
  let up = Chan[Int].new(cap: 4096)
  let began = Atomic[Int].new(0)
  let ended = Atomic[Int].new(0)
  let kept = Atomic[Int].new(0)
  let id = %d
  let r = task.isolate(fn() -> Int ! Bad {
    scope s {
      for i in 0..%d {
        s.spawn(fn() {
        let own0 = mk_%s(i)
        let own = mk_str(i)
        began.add(if dg_%s(own0) == dg_%s(mk_%s(i)) { 1 } else { 50 })
        defer ended.add(if own.len() > 0 { 1 } else { 100 })
        up.send(i)
        %s
        })
      }
      s.spawn(fn() -> Int ! Bad {
        %sif %s(id) != 0 || id > 0 {
          %s
        }
        Ok(0)
      })
      %s.recv()
      kept.add(5000)
    }
    Ok(1)
  })
  let code = match r {
    Ok(v) => v
    Err(Faulted(info)) => if info.msg.len() > 0 { 77 } else { 78 }
    Err(Failed(e)) => match e {
      Code(c) => c
    }
  }
  code + (began.get() - ended.get()) * 1000003 + kept.get() + other.len()
`, k.typ, id, n, k.name, k.name, k.name, k.name, wait, ready, wt, fail, body)
	if fault {
		return res, 77
	}
	return res, id
}

// server: a background task answers requests that carry their reply
// channel; clients are foreground tasks.
func (g *tasks) server() (string, int64) {
	n, per, srv := g.in(1, 8), g.in(1, 40), g.in(1, 4)
	wt, w := g.w()
	var sum int64
	for i := range int64(n * per) {
		sum += (w(i) + 1 + taskDigits(i)) & 65535
	}
	return fmt.Sprintf(`  let reqs = Chan[Req].new(cap: %d)
  let sum = Atomic[Int].new(0)
  let stopped = Atomic[Int].new(0)
  scope s {
    let served = Chan[Int].new(cap: %d)
    for _ in 0..%d {
      s.spawn_background(fn() {
        defer stopped.add(1)
        served.send(1)
        for q in reqs {
          q.reply.send(%s(q.x).wrapping_add(q.note.len()))
        }
      })
    }
    for _ in 0..%d {
      served.recv()
    }
    let hs = init(%d, fn(c) {
      s.spawn(fn() {
        let reply = Chan[Int].new(cap: %d)
        for i in 0..%d {
          let x = c * %d + i
          reqs.send(Req{x: x, note: "n${x}", reply: reply})
          sum.add((reply.recv() ?? 0) & 65535)
        }
      })
    })
    for h in hs {
      h.await
    }
  }
  sum.get().wrapping_add((stopped.get() - %d) * 1000003)
`, g.in(0, 3), srv, srv, wt, srv, n, g.in(0, 1), per, per, srv), sum
}

// early: a loop whose scope returns early past tasks that wait.
func (g *tasks) early() (string, int64) {
	n, k, at := g.in(1, 25), g.kind(), g.in(0, 12)
	wt, w := g.w()
	exit := "return acc"
	if g.one(2) {
		exit = "break"
	}
	var acc int64
	for i := range int64(at + 1) {
		acc += w(i) + k.dg(i)
	}
	return fmt.Sprintf(`  let began = Atomic[Int].new(0)
  let ended = Atomic[Int].new(0)
  let run = fn() -> Int {
    var acc = 0
    for round in 0..1000 {
      scope s {
        let c = Chan[%s].new()
        let idle = Chan[%s].new()
        for i in 0..%d {
          s.spawn(fn() {
            let own = [mk_%s(i), mk_%s(round)]
            began.add(1)
            defer ended.add(own.len())
            idle.send(own[1])
          })
        }
        s.spawn(fn() { c.send(mk_%s(round)) })
        acc = acc.wrapping_add(match c.recv() {
          Some(v) => dg_%s(v)
          None => -1
        })
        acc = acc.wrapping_add(%s(round))
        if round == %d {
          %s
        }
        s.cancel()
      }
    }
    acc
  }
  let got = run()
  got.wrapping_add((began.get() * 2 - ended.get()) * 1000003)
`, k.typ, k.typ, n, k.name, k.name, k.name, k.name, wt, at, exit), acc
}

// mapped: task.map_concurrent, where some items fail.
func (g *tasks) mapped() (string, int64) {
	n, limit, bad, k := g.in(0, 90), g.in(1, 9), g.in(2, 9), g.kind()
	wt, w := g.w()
	var h int64
	for i := range int64(n) {
		if i%int64(bad) == 1 {
			h = h*31 - i
		} else {
			h = h*31 + (k.dg(i) ^ w(i))
		}
	}
	return fmt.Sprintf(`  let now = Atomic[Int].new(0)
  let over = Atomic[Int].new(0)
  let rs = task.map_concurrent(init(%d, fn(i) { i }), %d, fn(i) -> (%s, Int) ! Bad {
    if now.add(1) > %d {
      over.add(1)
    }
    defer now.add(-1)
    let v = mk_%s(i)
    if i %% %d == 1 {
      return Err(Bad.Code(n: i))
    }
    Ok((v, %s(i)))
  })
  var h = 0
  for r in rs {
    h = h.wrapping_mul(31).wrapping_add(match r {
      Ok((v, x)) => dg_%s(v) ^ x
      Err(Code(c)) => -c
    })
  }
  h.wrapping_add(over.get() * 1000003)
`, n, limit, k.typ, limit, k.name, bad, wt, k.name), h
}

// tree: nested scopes, a task for each branch.
func (g *tasks) tree(no int) (string, int64) {
	depth := g.in(1, 7)
	wt, w := g.w()
	own, use, held := g.held("n")
	fmt.Fprintf(&g.funs, `fn tree%d(d: Int, n: Int) -> Int {
  %s
  if d == 0 {
    return %s(n)
  }
  let sub = scope s {
    let l = s.spawn(fn() { tree%d(d - 1, n * 2) })
    let r = %s
    l.await.wrapping_mul(3).wrapping_add(r)
  }
  sub ^ (%s)
}

`, no, own, wt, no, []string{fmt.Sprintf("tree%d(d - 1, n * 2 + 1)", no), fmt.Sprintf("s.spawn(fn() { tree%d(d - 1, n * 2 + 1) }).await", no)}[g.r.Intn(2)], use)
	var run func(d int, n int64) int64
	run = func(d int, n int64) int64 {
		if d == 0 {
			return w(n)
		}
		return (run(d-1, n*2)*3 + run(d-1, n*2+1)) ^ held(n)
	}
	return fmt.Sprintf("  tree%d(%d, 1)\n", no, depth), run(depth, 1)
}

func (g *tasks) program(seed int64) string {
	var main strings.Builder
	for range g.in(2, 4) {
		g.work()
	}
	n := g.in(3, 6)
	for i := range n {
		var body string
		var want int64
		switch g.r.Intn(9) {
		case 0:
			body, want = g.pipeline()
		case 1:
			body, want = g.selecting()
		case 2:
			body, want = g.awaits()
		case 3:
			body, want = g.locked()
		case 4, 5:
			body, want = g.failing()
		case 6:
			body, want = g.server()
		case 7:
			body, want = g.early()
		case 8:
			if g.one(2) {
				body, want = g.mapped()
			} else {
				body, want = g.tree(i)
			}
		}
		fmt.Fprintf(&g.funs, "fn t%d() -> Int {\n%s}\n\n", i, body)
		// again: a second run finds what the first left behind
		times := g.in(1, 3)
		fmt.Fprintf(&main, "  for _ in 0..%d {\n    os.stdio.println(\"%d ${t%d()}\")\n  }\n", times, i, i)
		for range times {
			fmt.Fprintf(&g.out, "%d %d\n", i, want)
		}
	}
	g.out.WriteString("canceled false\n")
	return fmt.Sprintf("// generated by progen.Tasks, seed %d\n", seed) + taskTypes + g.funs.String() + "fn main(os: Os) {\n" + main.String() + "  os.stdio.println(\"canceled ${task.is_canceled()}\")\n}\n"
}
