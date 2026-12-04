# JSONTestSuite parsing files

`test_parsing/` holds the 318 files of JSONTestSuite's `test_parsing`
folder, copied unchanged from https://github.com/nst/JSONTestSuite at
commit 1ef36fa01286573e846ac449e8683f8833c5b26a (MIT license, Copyright
(c) 2016 Nicolas Seriot; `LICENSE` is the suite's license file). Task
#1350, 2026-12-04.

- `y_` files (95) must parse, `n_` files (188) must be rejected, and `i_`
  files (35) are left to the parser.
- `want.txt`: for each file, Go's `json.Valid` and `json.Unmarshal` into
  an `any` (ok, or the error text in hex), from `go run gen.go` with
  go1.26.11.
- `go_rows.txt`: rows from Go's decode_test.go, encode_test.go and
  scanner_test.go that std/json's API can express (number forms,
  escapes and lone surrogates, invalid UTF-8, HTML escaping, duplicate
  keys, structure errors, the 10000 level nesting limit), with Go's
  result; also written by gen.go.

std/native/json_test.xo checks every file and row against them: the
JSONTestSuite test and the Go rows test. Where this module's error text
or value differs from Go's, the test names the file in JTS_KNOWN or
GO_ROWS_KNOWN with the reason.

## The i_ files

Go's Unmarshal and std/json accept and reject the same `i_` files (the
test checks it). Invalid UTF-8 and lone surrogates become U+FFFD in
both.

| Files | Go Valid | Go Unmarshal | std/json `decode[Value]` |
|---|---|---|---|
| i_number_huge_exp, i_number_neg_int_huge_exp, i_number_pos_double_huge_exp, i_number_real_neg_overflow, i_number_real_pos_overflow | true | error: cannot unmarshal number into float64 | error: number out of range |
| i_number_double_huge_neg_exp, i_number_real_underflow | true | ok (0) | ok (0) |
| i_number_too_big_neg_int, i_number_too_big_pos_int, i_number_very_big_negative_int | true | ok (float64) | ok |
| i_object_key_lone_2nd_surrogate and the 19 i_string files with lone surrogates or invalid UTF-8 | true | ok (U+FFFD) | ok (U+FFFD) |
| i_string_UTF-16LE_with_BOM, i_string_utf16BE_no_BOM, i_string_utf16LE_no_BOM, i_structure_UTF-8_BOM_empty_object | false | error: invalid character | error: invalid character |
| i_structure_500_nested_arrays | true | ok | ok |
