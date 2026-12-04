# std/multipart Go test bodies

go_bodies.txt holds the bodies of Go's mime/multipart tests
(multipart_test.go and formdata_test.go, go1.26.11; copyright The Go
Authors under the BSD license in LICENSE) with Go's NextPart and ReadForm
answers, for std/multipart_test.xo's "as Go's mime/multipart tests" (task
#1340). nested-mime is Go's testdata file of the same name (TestNested).
gen_tables.go is the tables and bodies extracted from Go's test source;
gen.go writes the rows. Regenerate from the repository root:

    go run std/testdata/multipart/gen.go std/testdata/multipart/gen_tables.go std/testdata/multipart std/testdata/multipart/go_bodies.txt
