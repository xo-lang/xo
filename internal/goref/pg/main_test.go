package main

import "testing"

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
		{1007, "{1,2,NULL}", "Array(items: [Integer(n: 1), Integer(n: 2), Null])"},
		{1007, "{}", "Array(items: [])"},
		{1007, "{{1,2},{3,4}}", "Array(items: [Array(items: [Integer(n: 1), Integer(n: 2)]), Array(items: [Integer(n: 3), Integer(n: 4)])])"},
		{1009, `{{"a b",NULL},{"NULL",c}}`, `Array(items: [Array(items: [Text(s: "a b"), Null]), Array(items: [Text(s: "NULL"), Text(s: "c")])])`},
		{1007, "{{{1},{2}}}", "Array(items: [Array(items: [Array(items: [Integer(n: 1)]), Array(items: [Integer(n: 2)])])])"},
		{1007, "[1:2]={1,2}", `Text(s: "[1:2]={1,2}")`},
		{1007, "{", `Text(s: "{")`},
	} {
		if got := val(c.oid, c.in); got != c.want {
			t.Errorf("val(%d, %q) = %s, want %s", c.oid, c.in, got, c.want)
		}
	}
}
