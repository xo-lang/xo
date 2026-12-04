# std/mime Go tables

go_tables.txt holds Go's mime test tables (encodedword_test.go and
mediatype_test.go, go1.26.11; copyright The Go Authors under the BSD
license in LICENSE) with Go's answers, for std/mime_test.xo's "as Go's
mime tests" (task #1340). gen_tables.go is those tables extracted from
Go's test source; gen.go checks each of Go's own expectations and writes
the rows. Regenerate from the repository root:

    go run std/testdata/mime/gen.go std/testdata/mime/gen_tables.go std/testdata/mime/go_tables.txt
