package main

import (
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

// TestValArrays: a value as std/sql reads it. A multi-dimensional array
// is nested Arrays since task #1776; the reference printed it as Text, and
// the drawn-result property (native/llrt/pg_test.xo, task #1519) failed on
// {{1,2},{3,4}} at seed 202 (task #2017).
func TestValArrays(t *testing.T) {
	for _, c := range []struct {
		oid  uint32
		in   string
		want string
	}{
		{1007, "{1,2,NULL}", "Array(items: [Integer(n: 1), Integer(n: 2), Null], dims: [ArrayDimension{length: 3, lower_bound: 1}])"},
		{1007, "{}", "Array(items: [], dims: [])"},
		{1007, "{{1,2},{3,4}}", "Array(items: [Integer(n: 1), Integer(n: 2), Integer(n: 3), Integer(n: 4)], dims: [ArrayDimension{length: 2, lower_bound: 1}, ArrayDimension{length: 2, lower_bound: 1}])"},
		{1009, `{{"a b",NULL},{"NULL",c}}`, `Array(items: [Text(s: "a b"), Null, Text(s: "NULL"), Text(s: "c")], dims: [ArrayDimension{length: 2, lower_bound: 1}, ArrayDimension{length: 2, lower_bound: 1}])`},
		{1007, "{{{1},{2}}}", "Array(items: [Integer(n: 1), Integer(n: 2)], dims: [ArrayDimension{length: 1, lower_bound: 1}, ArrayDimension{length: 2, lower_bound: 1}, ArrayDimension{length: 1, lower_bound: 1}])"},
		{1007, "[1:2]={1,2}", "Array(items: [Integer(n: 1), Integer(n: 2)], dims: [ArrayDimension{length: 2, lower_bound: 1}])"},
		{1007, "[0:1][-1:0]={{1,2},{3,4}}", "Array(items: [Integer(n: 1), Integer(n: 2), Integer(n: 3), Integer(n: 4)], dims: [ArrayDimension{length: 2, lower_bound: 0}, ArrayDimension{length: 2, lower_bound: -1}])"},
		{1007, "{", `Text(s: "{")`},
		// task #2036 (seed 206): a quoted element with no closing quote,
		// or with more after its quote, is no array to pgtype or std/sql
		{1009, `{"x\\y#}`, `Text(s: "{\"x\\\\y#}")`},
		{1009, `{"a"b}`, `Array(items: [Text(s: "a"), Text(s: "b")], dims: [ArrayDimension{length: 2, lower_bound: 1}])`},
		{1009, `{"a\"b",c}`, `Array(items: [Text(s: "a\"b"), Text(s: "c")], dims: [ArrayDimension{length: 2, lower_bound: 1}])`},
		{1007, "{{1},{3,4}}", `Text(s: "{{1},{3,4}}")`},
	} {
		if got := val(c.oid, c.in); got != c.want {
			t.Errorf("val(%d, %q) = %s, want %s", c.oid, c.in, got, c.want)
		}
	}
}

// TestValTimestamptzSecondsOffset: an offset with seconds or past 24
// hours reads as the instant, as pgtype and std/sql read it; the reference printed it as
// Text and the drawn-result property failed at seed 202 (task #2017).
func TestValTimestamptzSecondsOffset(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"2024-01-02 03:04:05+00:00:12", "At(t: 2024-01-02T03:03:53Z)"},
		{"2024-01-02 03:04:05-01:30:30", "At(t: 2024-01-02T04:34:35Z)"},
		{"2024-01-02 03:04:05+05", "At(t: 2024-01-01T22:04:05Z)"},
		{"2024-01-02 03:04:05.5+02:00", "At(t: 2024-01-02T01:04:05.5Z)"},
		// pgtype's parseOffset bounds hours by int32 seconds, not 24 (seed 203)
		{"2024-01-02 03:04:05-48", "At(t: 2024-01-04T03:04:05Z)"},
		{"2024-01-02 03:04:05+00:60", `Text(s: "2024-01-02 03:04:05+00:60")`},
		{"infinity", `Text(s: "infinity")`},
		{"2024-01-02T03:04:05+00", `Text(s: "2024-01-02T03:04:05+00")`},
	} {
		if got := val(1184, c.in); got != c.want {
			t.Errorf("val(1184, %q) = %s, want %s", c.in, got, c.want)
		}
	}
}

// TestColTypesInvalidName: a column name that is not UTF-8 has a U+FFFD for
// each bad byte, as Xo's Str and the Row line have (sql fuzz seed 351,
// task #2017: "\xff\xff\xff\xff" was one U+FFFD here, four in Xo).
func TestColTypesInvalidName(t *testing.T) {
	got := colTypes([]pgconn.FieldDescription{{Name: "a\xff\xff\xff\xffb", DataTypeOID: 23}})
	if want := "types a\uFFFD\uFFFD\uFFFD\uFFFDb:INT4:-:-"; got != want {
		t.Errorf("colTypes = %q, want %q", got, want)
	}
}
