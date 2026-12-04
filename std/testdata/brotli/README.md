# std/brotli conformance data (task #1341)

- `google/`: every `*.compressed*` stream of google/brotli v1.2.0's
  `tests/testdata` (MIT License, Copyright Google Inc.), byte for byte,
  and `random_chunks` (an original with no stream there). `andybalholm/`: the
  files andybalholm's tests read (Isaac.Newton-Opticks.txt, public domain;
  issue22, gunzipped) as the CLI's quality 11 streams (`.br`). The originals
  are not stored: `want.txt` holds each one's length and SHA-256.
- `want.txt`: written by `gen.go` with andybalholm/brotli v1.2.2 (MIT
  License; the Go port std/brotli follows) and the brotli 1.2.0 CLI.
  Rows (tab separated):
  - `decode NAME LEN SHA256`: the stream's original.
  - `mut NAME OP ARG GO CLI`: a changed stream (`cut N` keeps the first N
    bytes, `flip N` flips bit N, `byte0 V` sets the first byte, `append
    HEX` adds bytes); GO is `ok LEN FNV64` or `err HEX(message)` from
    andybalholm's Reader, CLI is the `brotli -dc` verdict.
  - `enc NAME Q W REF LEN SHA256`: andybalholm's encode of NAME's original
    at quality Q and window W (its length and SHA-256), which the CLI
    decodes to the original; REF is the CLI's size at the same settings.
- `gen.go` checks that the CLI and andybalholm decode every stream to its
  original, reports each changed stream where the two disagree, and
  fails if the CLI cannot decode an encode. To rerun it:

      git clone --depth 1 -b v1.2.0 https://github.com/google/brotli gb
      mkdir ref && cd ref && go mod init ref && go get github.com/andybalholm/brotli@v1.2.2
      cp XO/std/testdata/brotli/gen.go . && go run gen.go ../gb/tests/testdata XO/std/testdata/brotli $(go env GOMODCACHE)/github.com/andybalholm/brotli@v1.2.2/testdata
