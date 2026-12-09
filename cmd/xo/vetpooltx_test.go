package main

import (
	"reflect"
	"testing"
)

// TestVetPoolTransaction covers XO0929 (task #1848, owner decision xw
// #815 C): Db.exec or Db.query of std/sql given SQL whose first statement
// starts a transaction, which the pool closes when the call gives its
// connection back (task #1806). Conn and Tx hold one connection, a
// statement that only mentions a transaction later, a value known only at
// run time and an allowed line do not report.
func TestVetPoolTransaction(t *testing.T) {
	src := `use std/sql

const START = "start transaction"

fn pool(db: sql.Db, q: Str) ! sql.SqlErr uses net.dial {
  db.exec("BEGIN")? // hit
  db.exec("  begin;")? // hit
  db.exec("-- open one\n/* note */ START TRANSACTION ISOLATION LEVEL SERIALIZABLE")? // hit
  db.exec("set autocommit=0")? // hit
  db.exec("SET AUTOCOMMIT = 0; INSERT INTO t VALUES (1)")? // hit
  db.query("BEGIN")? // hit
  db.exec(START)? // hit
  db.exec(q: "begin")? // hit
  db.exec("SET autocommit = 1")?
  db.exec("INSERT INTO t VALUES (1); BEGIN")?
  db.exec("BEGINNING")?
  db.exec("SELECT 'BEGIN'")?
  db.exec(q)?
  // xo:allow XO0929 the server runs one statement per call in this test
  db.exec("BEGIN")?
}

fn held(db: sql.Db) ! sql.SqlErr uses net.dial {
  let c = db.conn()?
  c.exec("BEGIN")?
  c.exec("SET autocommit = 0")?
  c.query("START TRANSACTION")?
  let tx = db.begin()?
  tx.exec("BEGIN")?
  tx.query("START TRANSACTION")?
}

fn main() {}
`
	got := vetCodes(t, src)
	want := markedLines(src, "// hit")
	if !reflect.DeepEqual(got["XO0929"], want) {
		t.Errorf("XO0929 at %v, want %v: %v", got["XO0929"], want, got)
	}
}
