# 0842: Standard Library (`std/`) vs `xo-lang/x` vs `xo-lang/ports` Boundary

Status: Accepted (owner approved 2026-12-28).

## Context

Before 1.0, Xo's standard library (`std/`) accumulated both foundational
cross-platform primitives and higher-churn ecosystem packages (RPC stacks,
message brokers, ML model file formats, and an early web/WASM UI framework).
Separately, `xo-lang/x` originally held 30 experimental Go library ports,
which conflicted with the Go/Xo mental model where `x/` denotes official
first-party extended packages maintained by the language team.

On 2026-12-28, the 30 Go library ports were renamed to `xo-lang/ports` and a
fresh public `xo-lang/x` repository was created, starting with `sys/windows`
(ADR 0840).

## Decision

Xo packages are organized into three clear tiers based on stability,
portability, capability requirements, and ownership:

### 1. `std/` (Core Standard Library, shipped with `xo`)

A package belongs in `std/` only when it is:
- Cross-platform and pure Xo (no `uses ffi` / `xo.mod` vouching required for
  callers).
- Foundational for backends, CLIs, or Xo's AI-native core (`task`, `time`,
  `http`, `tls`, `crypto`, `json`, `toml`, `jwt`, `sql`, `sqlite`, `simd`,
  `ndarray`, `quant`, `compress`, `image`, `testing`, `cli`, `proctree`, etc.).
- Backed by a frozen or low-churn specification compatible with a 1.0
  stability guarantee.

### 2. `xo-lang/x` (Official First-Party Extended Packages, independent semver)

Maintained by the Xo team under `github.com/xo-lang/x/<pkg>`, for official
packages that belong outside `std/`'s 1.0 stability and capability boundary:
- **OS-specific `extern "<os>"` FFI bindings (`uses ffi`):**
  `x/sys/windows`, `x/sys/darwin`, `x/sys/linux` (ADR 0840).
- **External-ecosystem RPC, wire, and broker protocols:**
  `x/protobuf` (7 packages: `protobuf`, `protodesc`, `protojson`, `protoparse`,
  `prototext`, `protowire`, `protowkt`), `x/grpc` (`grpc`, `grpchealth`,
  `grpcreflect`), `x/otlp`, `x/amqp` (`amqp`, `amqptest`).
- **External ML model file formats:**
  `x/gguf`, `x/safetensors`.
- **High-churn frameworks and formats:**
  `x/ui` (shared-state web/WASM UI framework, ADR 0659), `x/yaml`.
- **Future first-party integrations:**
  `x/ai`, `x/ssh`, `x/oauth2`, and similar fast-moving external specs.

### 3. `xo-lang/ports` (Community / Third-Party Library Ports)

Experimental ports of third-party libraries (such as Go libraries) that carry
upstream licenses (`THIRD_PARTY_LICENSES.md`, `upstream.json`) and are
maintained separately from first-party Xo packages.

Standalone cloud and vendor SDKs (`xo-lang/aws`, `xo-lang/azure`,
`xo-lang/gcp`, `xo-lang/openai`) remain in their own dedicated repositories.

## Migration Plan

1. Add `x/sys/darwin` and `x/sys/linux` alongside `x/sys/windows` in
   `xo-lang/x` using ADR 0840 `extern` blocks and `xo bind --check`.
2. Migrate the 16 `std/` packages listed under Tier 2 (`protobuf` x7,
   `grpc` x3, `otlp`, `amqp` x2, `gguf`, `safetensors`, `ui`, `yaml`) in two
   stages:
   - **Stage A:** Copy into `xo-lang/x` as independent subdirectory modules
     with full tests passing `scripts/check.sh`.
   - **Stage B:** Update callers in `xo` and downstream repos (`llm`, `visor`,
     `pkgsite`, etc.), then remove the migrated packages from `xo/std/` and
     update `spec/std.md` and `std/evidence/`.

## Consequences

- `std/` stays focused, capability-clean, faster to build and cache, and
  realistic to freeze at 1.0.
- `xo-lang/x` packages can iterate on independent semver cycles without
  waiting for compiler releases or bloating `std/`.
- `xo-lang/ports` keeps third-party licensed ports cleanly separated from
  first-party Xo packages.
