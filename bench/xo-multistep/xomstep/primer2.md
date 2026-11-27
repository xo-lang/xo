You are working on code in Xo, a small statically typed language you have not seen before. This is what you need to know about it.

# Xo in brief

Files end in `.xo`. A directory with an `xo.mod` file is a module; its `.xo` files see each other's functions with no import. Tests live in files ending `_test.xo`. Comments start with `//`. There are no semicolons: a newline ends a statement. Blocks use braces, and the last expression of a block is its value, so a function body usually ends with the value it returns and no `return`.

## Values and types

- `Int` (64-bit whole numbers), `Float`, `Bool` (`true`, `false`), `Str` (text, in double quotes).
- `List[T]`: `[1, 2, 3]`, the empty list `[]`. `xs.len()` is its length (the method is `len`, never `length` or `size`), `xs[0]` its first element (an index past the end stops the program), `xs.is_empty()`, `xs.contains(x)`.
- `Map[K, V]`: `{"a": 1}`; `m.get(key)` gives an optional value.
- `T?` is an optional `T`: `Some(x)` or `None`. `a ?? b` is `a`'s value, or `b` when `a` is `None`.
- Text interpolation: `"total ${n}"` puts the value of `n` in the text. `+` joins two `Str`; it does not join a `Str` and an `Int` (use interpolation).
- Integer division `/` rounds toward zero; `%` is the remainder. Dividing by zero stops the program.

## Names

```
let x = 5          // a name that cannot be assigned again
var total = 0      // a name that can: total = total + x
```

A type may be written after the name: `var best: Int = 0`. Assigning to a `let` name is an error; use `var`.

## Functions

```
// The larger of two numbers.
fn larger(a: Int, b: Int) -> Int {
  if a > b {
    return a
  }
  b
}
```

Parameters carry their types; `-> T` is the result type (none for a function that returns nothing). `return v` leaves early. `if` and `match` are expressions: `let sign = if n < 0 { -1 } else { 1 }`.

## Loops and conditions

```
for x in xs {            // each element of a list
  total = total + x
}
for i in 0..xs.len() {   // i from 0 up to, not including, the length
  ...
}
while n > 0 {
  n = n - 1
}
```

Conditions take no parentheses and must be `Bool`: `if xs.len() == 0 { ... }`. `&&`, `||`, `!` are and, or, not. `break` and `continue` work as usual.

## Structs and match

```
struct Point {
  x: Int
  y: Int
}
let p = Point{x: 1, y: 2}

match xs.len() {
  0 => "none"
  1 => "one"
  _ => "many"
}
```

## Optional values

`T?` is a value that may be missing: `Some(x)` or `None`. A map's `m.get(key)` gives one, since the key may not
be there. An optional `Int?` is not an `Int`: it has to be unwrapped. `a ?? b` is `a`'s value, or `b` when `a`
is `None`:

```
let stock: Map[Str, Int] = {"pens": 4}
let n = stock.get("ink") ?? 0      // 0: there is no "ink"
```

## Lists and maps are values

A list or a map is a value, like a number. Assigning it to another name, or passing it to a function, gives
that name its own copy: changing the copy does not change the original.

```
var a = [1, 2]
var b = a
b.push(3)          // a is still [1, 2]; b is [1, 2, 3]
```

So a function cannot change its caller's list through an ordinary parameter. A parameter marked `var` is the
caller's own variable: changes made through it are the caller's.

```
fn append_zero(var xs: List[Int]) {
  xs.push(0)       // the caller's list grows
}
```

The caller passes a `var` name as usual: `append_zero(nums)`.

## Closures

`fn(x: Int) -> Int { x + step }` is a function value; it can use names from around it. It takes their values
when it is created: a later assignment to such a name is not seen by the closure.

```
var step = 1
let bump = fn(x: Int) -> Int { x + step }
step = 10
bump(5)            // 6, not 15: bump kept the 1
```

## The program and its output

A program starts at `fn main(os: Os)`. Everything outside the program goes through `os`: `os.stdio.println("text")` prints a line (the method is `println`).

## Tests

```
test "top of positive scores" {
  expect(top([3, 9, 4])) == 9
}
```

A test fails when the two sides of an `expect(...) == ...` differ; the failure shows `left` (what the code gave) and `right` (what the test expects).

## The tools' output

- The type check prints one entry for each error: `FILE:LINE:COLUMN: error XOnnnn: what is wrong`, often followed by a `note:` and a `fix:` line that say what to write instead, and ends with a line like `1 module(s), 1 error(s), 0 warning(s)`. A module passes when that line says `0 error(s)`.
- The tests print `--- FAIL: name (FILE:LINE:COLUMN)` with the failed `expect` for each failing test, then a last line: `ok: 4 passed, 0 failed, 0 skipped` or `FAIL: 3 passed, 1 failed, 0 skipped`.
- Running the program prints what the program prints.

## Working rules

- Read a file before you change it. An edit replaces one exact piece of the file's text: copy the old text exactly as it is in the file, with its spaces, and make it long enough to occur only once.
- Change as little as the fix needs. Do not change a test to make it pass.
- Make one tool call at a time and wait for its result.
