# std/htmlent changes

## 2026-12-04: test: Go's entity value length rule, C1 replacement table and longest legacy name

- Kind: test
- Commit: this commit
- Found by: task #1299 (the table invariants and lookups were tested; Go's TestEntityLength and replacementTable were not)
- Go reference: html entity_test.go TestEntityLength and entity.go replacementTable (go1.26.11)
- Test: std/htmlent_test.xo "as Go's html TestEntityLength: every entity's value fits its escaped text", "the C1 replacement table is Go's replacementTable, in order", "LONGEST_ENTITY_WITHOUT_SEMICOLON is the longest name without ;"
- Shipped in: not yet released

Every entity's value is no longer than its escaped text, every name without a semicolon is
a legacy one (at most six characters), and REPLACEMENT is Go's 32 C1 substitutes in order.
std/htmlent is internal: its callers are std/html and std/htmltok.
