module x509goref

// std/x509 follows Go 1.27.4 for parse error texts (task #871), so this
// reference runs that Go: the go command (GOTOOLCHAIN=auto) switches to
// it when building here (toolchain.md "Corpora that follow a newer Go
// than go.mod's").
go 1.27.4
