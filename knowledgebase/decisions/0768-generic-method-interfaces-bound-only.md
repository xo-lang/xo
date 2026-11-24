# 0768: An interface with a generic method is a bound only

Status: Accepted (xw decision #375, recorded by the lead 2026-11-24; task
#856)

## Context

An interface method may declare type parameters of its own:

```
interface Shuffler {
  fn shuffle[T](self, xs: List[T]) -> List[T]
}
```

The Go backend ran a call through a value of such an interface with a
type switch over the module's implementing types (Go itself has no
generic interface methods). The native backends (arm64, x86-64, LLVM)
dispatch through a method table, one slot per method name, and a
generic method has one instance per type argument, so no table can hold
it: those programs failed with XO1201. Decision 0746 stage 4 (task #821)
removed the Go backend on 2026-11-24, which left the form running
nowhere; its golden (generic_iface_method) was parked.

A call through a generic bound (`fn run[S: Shuffler](s: S)`) needs no
table: the body is instantiated for the type, so the call names the
type's method. On 2026-11-24 that also failed natively with XO1201 "the
type `T`": the bound call instantiated the type's method with the
receiver's type arguments only, not the call's own.

## Decision

Rust's rule (a trait with a generic method is not object safe):

1. An interface may declare a method with its own type parameters. Such
   an interface is a generic bound only, never a value.
2. A conversion to it (an argument, a return, a `let`, a list element,
   any assignment) and a call of such a method through a value of the
   interface are check errors, `XO0442`, on every target. The code is
   permanent: it names a rule, not a missing feature.
3. A call through a bound works on every backend: the type's method is
   instantiated with the receiver's type arguments followed by the
   call's own (task #856 commit 1, golden generic_iface_method_bound).
4. The prelude's `Rand` keeps its generic `shuffle` as a value, as
   decision 0307's special case.

## Consequences

- Programs that passed such an interface as a value fail to check with
  XO0442 (a CHANGELOG Breaking entry, beside #821's). The fix: take the
  value through a bound, or put the type parameter on the interface
  (`interface Shuffler[T]`) with non-generic methods.
- No std or compiler code declared such an interface except the
  prelude's Rand (searched 2026-11-24).
- The native backends need no dispatch for generic methods, and the
  error says why at the conversion instead of XO1201 deep in lowering.
- test/errorcheck/generic_iface_method holds the parked golden's
  program, each call and conversion marked XO0442.

## Alternatives

- Native dispatch like the Go backend's type switch over the module's
  implementing types: closed world only (a type from another module
  breaks it), code size per call, and a second dispatch path to keep on
  three backends. Not chosen (xw #375).
- Dictionary passing (a slot holding a generic thunk taking type
  descriptors): needs runtime type descriptors for every T, which the
  native backends do not have. Not chosen.
- Leaving XO1201 ("support is planned"): it promises support that would
  not come. Not chosen.
