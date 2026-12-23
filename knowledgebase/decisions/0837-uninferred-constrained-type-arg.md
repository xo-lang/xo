# 0837: a constrained type argument nothing determines is XO0402 at the constructor

Status: Accepted (owner, 2026-12-23, on the lead's recommendation, xw
message #2904). Spec: core 2.7.

## Context

progen.Generics (2026-12-23) wrote `let c = Ei.L(x: A{n: 1})` for
`enum Ei[X: Cell, Y: Cell]`. Nothing says what `Y` is. The checker
recorded XO0402 candidates for function calls only, so the constructor
passed, and the build ended in XO1201, "not available on the native
backends yet: the method `sum` of `_` through an interface", placed inside
`Ei`'s method and not at the constructor. When no method of the constraint
was called on `Y`, the program compiled and ran.

## Decision

Constructors (struct literals, variants, newtypes) record each constrained
type parameter they leave to inference. One still open when the function
is checked is XO0402 at the constructor. Constructors that share the
variable (`c = Ei.L(...)` again) give one error, at the first. A parameter
without a constraint may stay open, as in `let x = None`.

## Consequences

- Breaking: a program that left such a parameter open and never called a
  method of its constraint compiled before; its author writes the type.
- This holds for every constraint, `Display` and `Ord` included.
- Test: test/errorcheck/uninferred_bounded_type_arg.

## Alternatives

- Treat the parameter as `Never`, which satisfies every interface (core
  2.4). Nothing would break, but a forgotten type argument would go
  unnoticed and show up as a mismatch where the value is stored or passed.
- Report unconstrained parameters too: `None` and `Ok(1)` in ordinary
  code would need types that nothing reads.
