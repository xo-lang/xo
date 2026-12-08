// Command archivegotests writes internal/stdtest/testdata/corpus/archivegotests,
// Go's archive test tables' in-memory cases, asked of internal/goref/archive:
// first archive/tar's TestReadTruncation (go1.26.11): four testdata archives
// sliced at the lengths its table lists, read one header at a time, and the
// count of headers and end class Go's reader reports. Each row cites the Go
// test (the // go: citation scripts/gotestparity counts).
//
//	go run ./scripts/archivegotests          # print the file
//	go run ./scripts/archivegotests -write   # write it
//
// The corpus slices the four archives (and their concatenation) by length,
// so the tables ride as five hex bases, not forty archives.
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// vec is one of archive/tar's TestReadTruncation inputs: a base archive
// (or their concatenation) cut to n bytes, or the empty input when base < 0.
type vec struct {
	label string
	base  int
	n     int
}

// vecs mirrors archive/tar's TestReadTruncation table (reader_test.go):
// data1 is testdata/gnu.tar, data2 testdata/ustar-file-reg.tar and ten zero
// blocks, pax testdata/pax-path-hdr.tar, sparse testdata/sparse-formats.tar,
// and trash 512 bytes of "garbage ". base 4 is data1 ahead of data2 for the
// one concatenated vector.
var vecs = []vec{
	{"empty", -1, 0},
	{"gnu[:511]", 0, 511},
	{"gnu[:512]", 0, 512},
	{"gnu[:1024]", 0, 1024},
	{"gnu[:1536]", 0, 1536},
	{"gnu[:2048]", 0, 2048},
	{"gnu", 0, -1},
	{"gnu[:2048]+ustar[:1536]", 4, 2048 + 1536},
	{"ustar[:511]", 1, 511},
	{"ustar[:512]", 1, 512},
	{"ustar[:1195]", 1, 1195},
	{"ustar[:1196]", 1, 1196},
	{"ustar[:1200]", 1, 1200},
	{"ustar[:1535]", 1, 1535},
	{"ustar[:1536]", 1, 1536},
	{"ustar[:1536]+trash[:1]", 1, 1536 + 1},
	{"ustar[:1536]+trash[:511]", 1, 1536 + 511},
	{"ustar[:1536]+trash", 1, 1536 + 512},
	{"ustar[:2048]", 1, 2048},
	{"ustar[:2048]+trash[:1]", 1, 2048 + 1},
	{"ustar[:2048]+trash[:511]", 1, 2048 + 511},
	{"ustar[:2048]+trash", 1, 2048 + 512},
	{"ustar[:2560]", 1, 2560},
	{"ustar[:2560]+trash[:1]", 1, 2560 + 1},
	{"ustar[:2560]+trash[:511]", 1, 2560 + 511},
	{"ustar[:2560]+trash", 1, 2560 + 512},
	{"ustar[:3072]", 1, 3072},
	{"pax", 2, -1},
	{"pax+trash[:1]", 5, 1024 + 1},
	{"pax+trash[:511]", 5, 1024 + 511},
	{"sparse[:511]", 3, 511},
	{"sparse[:512]", 3, 512},
	{"sparse[:3584]", 3, 3584},
	{"sparse[:9200]", 3, 9200},
	{"sparse[:9216]", 3, 9216},
	{"sparse[:9728]", 3, 9728},
	{"sparse[:10240]", 3, 10240},
	{"sparse[:11264]", 3, 11264},
	{"sparse", 3, -1},
	{"sparse+trash", 6, -1},
}

func main() {
	write := flag.Bool("write", false, "write the corpus file")
	flag.Parse()
	root, err := repoRoot()
	check(err)
	data, err := goData(root)
	check(err)
	trash := strings.Repeat("garbage ", 64) // exactly 512 bytes
	bases := []string{
		data["gnu.tar"],
		data["ustar-file-reg.tar"] + strings.Repeat("\x00", 10*512),
		data["pax-path-hdr.tar"],
		data["sparse-formats.tar"],
		data["gnu.tar"] + data["ustar-file-reg.tar"] + strings.Repeat("\x00", 10*512),
		data["pax-path-hdr.tar"] + trash,
		data["sparse-formats.tar"] + trash,
	}
	ref, err := buildRef(root)
	check(err)
	defer os.Remove(filepath.Dir(ref))
	var rows []string
	for _, v := range vecs {
		var in string
		if v.base >= 0 {
			in = bases[v.base]
			if v.n >= 0 {
				in = in[:v.n]
			}
		}
		want, err := ask(ref, "trunc", hex.EncodeToString([]byte(in)))
		check(err)
		rows = append(rows, fmt.Sprintf("\t// go: TestReadTruncation\n\t(%s, %d, %d, %s),",
			xoStr(v.label), v.base, len(in), xoStr(want)))
	}
	var zipRows []string
	addZip := func(test, kind, in string) {
		want, err := ask(ref, kind, hex.EncodeToString([]byte(in)))
		check(err)
		zipRows = append(zipRows, fmt.Sprintf("\t// go: %s\n\t(%s, %s, %s),",
			test, xoStr(kind), xoStr(in), xoStr(want)))
	}
	// TestWriterComment's four comments: two round trips, the longest one,
	// and one byte over the limit (the long ones by length, to keep the
	// corpus small)
	for _, c := range []string{"hi, hello", "hi, こんにちわ"} {
		addZip("TestWriterComment", "zipcomment", c)
	}
	for _, n := range []int{65535, 65536} {
		addZip("TestWriterComment", "zipcommentlen", fmt.Sprintf("%d", n))
	}
	// TestWriterUTF8's valid-UTF-8 rows (its invalid names are Shift JIS and
	// a forced nonUTF8 flag, which Xo strings cannot hold): name, comment
	for _, c := range [][2]string{
		{"hi, hello", "in the world"},
		{"hi, こんにちわ", "in the world"},
		{"hi, hello", "in the 世界"},
		{"hi, こんにちわ", "in the 世界"},
		{"the replacement rune is �", "the replacement rune is �"},
	} {
		addZip("TestWriterUTF8", "zipflags", c[0]+"\x1f"+c[1])
	}
	// TestOpenReaderInsecurePath's archive, which Go flags ErrInsecurePath
	// because its only name leaves the root; std/archive's unzip refuses it
	var unzipRows []string
	if b, ok := insecureArchive(goFile("archive", "zip", "reader_test.go")); ok {
		want, err := ask(ref, "unzip", hex.EncodeToString(b))
		check(err)
		unzipRows = append(unzipRows, fmt.Sprintf("\t// go: TestOpenReaderInsecurePath\n\t(%s, %s),",
			xoStr(hex.EncodeToString(b)), xoStr(want)))
	}
	// TestWriterDirAttributes: a directory's local header carries no method,
	// sizes, crc or data descriptor
	zipRows = append(zipRows, fmt.Sprintf("\t// go: TestWriterDirAttributes\n\t(%s, %s, %s),",
		xoStr("zipdirattr"), xoStr(""), xoStr("zeroed")))
	var moreRows []string
	addMore := func(test, kind, in string) {
		want, err := ask(ref, kind, hex.EncodeToString([]byte(in)))
		check(err)
		moreRows = append(moreRows, fmt.Sprintf("\t// go: %s\n\t(%s, %s, %s),",
			test, xoStr(kind), xoStr(in), xoStr(want)))
	}
	addMore("TestWriterTime", "ziptime", "")
	addMore("TestWriterCopy", "zipcopy", "")
	addMore("TestWriterOffset", "zipoffset", "")
	addMore("TestUSTARLongName", "ustarlong", "")
	out := render(bases, rows, zipRows, unzipRows, moreRows)
	if *write {
		p := filepath.Join(root, "internal", "stdtest", "testdata", "corpus", "archivegotests", "archivegotests_test.xo")
		check(os.MkdirAll(filepath.Dir(p), 0o755))
		check(os.WriteFile(p, []byte(out), 0o644))
		fmt.Fprintf(os.Stderr, "archivegotests: wrote %s (%d rows)\n", p, len(rows))
		return
	}
	os.Stdout.WriteString(out)
}

// goData reads the four archive/tar testdata archives.
func goData(root string) (map[string]string, error) {
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return nil, fmt.Errorf("go env GOROOT: %v", err)
	}
	dir := filepath.Join(strings.TrimSpace(string(out)), "src", "archive", "tar", "testdata")
	m := map[string]string{}
	for _, name := range []string{"gnu.tar", "ustar-file-reg.tar", "pax-path-hdr.tar", "sparse-formats.tar"} {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		m[name] = string(b)
	}
	return m, nil
}

// goFile is a file of Go's source tree.
func goFile(pkg1, pkg2, name string) string {
	out, err := exec.Command("go", "env", "GOROOT").Output()
	check(err)
	return filepath.Join(strings.TrimSpace(string(out)), "src", pkg1, pkg2, name)
}

// bytesOf evaluates a []byte literal of byte values.
func bytesOf(e ast.Expr) ([]byte, bool) {
	cl, ok := e.(*ast.CompositeLit)
	if !ok {
		return nil, false
	}
	var out []byte
	for _, el := range cl.Elts {
		lit, ok := el.(*ast.BasicLit)
		if !ok || lit.Kind != token.INT {
			return nil, false
		}
		v, err := strconv.ParseInt(lit.Value, 0, 64)
		if err != nil || v < 0 || v > 255 {
			return nil, false
		}
		out = append(out, byte(v))
	}
	return out, true
}

// insecureArchive reads TestOpenReaderInsecurePath's data literal.
func insecureArchive(file string) ([]byte, bool) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, file, nil, 0)
	if err != nil {
		return nil, false
	}
	var out []byte
	ok := false
	ast.Inspect(f, func(x ast.Node) bool {
		as, is := x.(*ast.AssignStmt)
		if !is || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
			return true
		}
		id, is := as.Lhs[0].(*ast.Ident)
		if !is || id.Name != "data" {
			return true
		}
		if b, good := bytesOf(as.Rhs[0]); good {
			out, ok = b, true
		}
		return false
	})
	return out, ok
}

// render is the corpus file.
func render(bases, rows, zipRows, unzipRows, moreRows []string) string {
	var b strings.Builder
	b.WriteString("// Generated by scripts/archivegotests from Go's archive/tar test\n")
	b.WriteString("// tables (BSD): archive/tar's TestReadTruncation reads its four\n")
	b.WriteString("// testdata archives cut to the lengths its table lists, one header at a\n")
	b.WriteString("// time, and Go's reader's count of headers and end class are the answer\n")
	b.WriteString("// (internal/goref/archive kind trunc). The bases are the archives, hex.\n")
	b.WriteString("// Do not edit: regenerate with go run ./scripts/archivegotests -write\n\n")
	b.WriteString("use std/archive\nuse std/time\n\n")
	b.WriteString("/// The four archives of the test's table, data1+data2, and each with trash: hex.\n")
	b.WriteString("const AR_BASES: List[Str] = [\n")
	for _, s := range bases {
		fmt.Fprintf(&b, "\t%s,\n", xoStr(hex.EncodeToString([]byte(s))))
	}
	b.WriteString("]\n\n")
	b.WriteString("/// (the case, the base (-1: empty), its length, go's answer \"count:class\")\n")
	b.WriteString("const AR_TRUNC: List[(Str, Int, Int, Str)] = [\n")
	for _, r := range rows {
		b.WriteString(r + "\n")
	}
	b.WriteString("]\n\n")
	b.WriteString("/// (the kind, the input, go's answer) from the zip tables\n")
	b.WriteString("const AR_ZIP: List[(Str, Str, Str)] = [\n")
	for _, r := range zipRows {
		b.WriteString(r + "\n")
	}
	b.WriteString("]\n\n")
	b.WriteString("/// (the kind, the input, go's answer) from the writer tables\n")
	b.WriteString("const AR_MORE: List[(Str, Str, Str)] = [\n")
	for _, r := range moreRows {
		b.WriteString(r + "\n")
	}
	b.WriteString("]\n\n")
	b.WriteString("/// (the archive hex, go's answer) for the insecure-path archive\n")
	b.WriteString("const AR_UNZIP: List[(Str, Str)] = [\n")
	for _, r := range unzipRows {
		b.WriteString(r + "\n")
	}
	b.WriteString("]\n\n")
	b.WriteString(`/// Go's end class from std/archive's error text.
fn ar_class(e: archive.ArchiveErr) -> Str {
  let m = e.display()
  if m.contains("unexpected EOF") {
    "unexpected"
  } else if m.contains("invalid tar header") {
    "header"
  } else if m.contains("is not a file or a directory") || m.contains("entry path") {
    "entry"
  } else {
    "other " + m
  }
}

/// The count of headers and end class std/archive's reader gives f.
fn ar_trunc(f: File) -> Str {
  var r = archive.tar_reader(f)
  var n = 0
  while true {
    match r.next() {
      Ok(None) => return "${n}:eof"
      Ok(Some(_)) => n += 1
      Err(e) => return "${n}:" + ar_class(e)
    }
  }
  fault("unreachable")
}

/// std/archive's answer to one zip table case, rendered as go's is.
fn ar_zip(kind: Str, input: Str) -> Str {
  if kind == "zipcomment" {
    ar_zipcomment(input, 0)
  } else if kind == "zipcommentlen" {
    let n = Int.parse(input) ?? 0
    ar_zipcomment("a".repeat(n), n)
  } else if kind == "zipflags" {
    ar_zipflags(input)
  } else if kind == "zipdirattr" {
    ar_zipdir()
  } else {
    fault("unknown kind ${kind}")
  }
}

fn ar_zipcomment(c: Str, n: Int) -> Str {
  match archive.zip([], comment: c) {
    Ok(b) => match archive.zip_reader(b) {
      Ok(r) => if n > 0 { "ok len=${n}" } else { "ok " + r.comment() }
      Err(_) => "err"
    }
    Err(e) => if "${e}".contains("too long") { "long" } else { "err" }
  }
}

fn ar_zipflags(input: Str) -> Str {
  let p = input.split("\u{1f}")
  let name = p[0]
  let comment = if p.len() > 1 { p[1] } else { "" }
  match archive.zip([archive.file(name, b"d")], comment: comment) {
    Ok(b) => match archive.zip_reader(b) {
      Ok(r) => {
        let fs = r.files()
        "${fs[0].flags} ${fs[0].path} ${r.comment()}"
      }
      Err(_) => "err"
    }
    Err(_) => "err"
  }
}

fn ar_zipdir() -> Str {
  match archive.zip([archive.dir("dir")]) {
    Ok(b) => {
      var i = -1
      for k in 0..(b.len() - 4) {
        if b[k] == 0x50 && b[k+1] == 0x4b && b[k+2] == 3 && b[k+3] == 4 {
          i = k
          break
        }
      }
      if i < 0 {
        return "no header"
      }
      var dd = false
      for k in 0..(b.len() - 4) {
        if b[k] == 0x50 && b[k+1] == 0x4b && b[k+2] == 7 && b[k+3] == 8 {
          dd = true
          break
        }
      }
      if b[i+6..i+10] == Bytes.zeroed(4) && b[i+14..i+26] == Bytes.zeroed(12) && !dd {
        "zeroed"
      } else {
        "not zeroed"
      }
    }
    Err(_) => "err"
  }
}

fn ar_entries(es: List[archive.Entry]) -> Str {
  es.map(fn(e: archive.Entry) -> Str {
    "${e.path}:${e.data.len()}:${if e.is_dir { "d" } else { "f" }}"
  }).join(",")
}

/// std/archive's answer to one further writer case.
fn ar_more(kind: Str) -> Str {
  if kind == "ziptime" {
    let t = time.parse("2017-10-31T21:11:57-07:00", time.RFC3339, time.utc()).or_fault("time")
    let e = archive.Entry{path: "test.txt", data: b"", mode: 0, is_dir: false, modified: t}
    match archive.zip([e]) {
      Ok(b) => match archive.zip_reader(b) {
        Ok(r) => "${r.files()[0].path} ${r.files()[0].modified.unix_nanos()}"
        Err(_) => "err"
      }
      Err(_) => "err"
    }
  } else if kind == "zipoffset" {
    let es = [archive.file("a.txt", b"hello"), archive.file("b", b"x")]
    let b = archive.zip(es, offset: 9).or_fault("zip")
    match archive.unzip(b) {
      Ok(gs) => ar_entries(gs)
      Err(_) => "err"
    }
  } else if kind == "ustarlong" {
    let p = "d".repeat(60) + "/" + "e".repeat(60) + "/file.txt"
    match archive.untar(archive.tar([archive.file(p, b"x")]).or_fault("tar")) {
      Ok(es) => es[0].path
      Err(_) => "err"
    }
  } else {
    fault("unknown kind ${kind}")
  }
}

test "go's writer tables answer as go does (task #1685)" {
  var bad: List[Str] = []
  for (kind, _input, want) in AR_MORE {
    let got = if kind == "zipcopy" {
      let a = archive.zip([archive.file("a.txt", b"hello"), archive.file("dir/b", b"x")]).or_fault("zip")
      let r = archive.zip_reader(a).or_fault("reader")
      var f = os.fs.create("more.zip") ?? _ => fault("create")
      var w = archive.zip_writer(f)
      for x in r.files() {
        w.copy(r, x) ?? _ => fault("copy")
      }
      w.close() ?? _ => fault("close")
      f.close() ?? _ => fault("close")
      match archive.unzip(os.fs.read("more.zip").or_fault("read")) {
        Ok(es) => ar_entries(es)
        Err(_) => "err"
      }
    } else if kind == "zipdirwrite" {
      var f = os.fs.create("dir.zip") ?? _ => fault("create")
      var w = archive.zip_writer(f)
      w.create("dir/") ?? _ => fault("create")
      w.write(b"") ?? _ => fault("write nil")
      match w.write(b"hello") {
        Ok(_) => "no error"
        Err(e) => if "${e}".contains("write to directory") { "write to directory" } else { "${e}" }
      }
    } else {
      ar_more(kind)
    }
    if got != want {
      bad.push("${kind}: got ${got}, go ${want}")
    }
  }
  if !bad.is_empty() {
    fault("${bad.len()} writer cases differ: ${bad.join("; ")}")
  }
}

test "go's zip table cases answer as go does (task #1685)" {
  var bad: List[Str] = []
  for (kind, input, want) in AR_ZIP {
    let got = ar_zip(kind, input)
    if got != want {
      bad.push("${kind}: got ${got}, go ${want}")
    }
  }
  for (hex, want) in AR_UNZIP {
    let b = Bytes.from_hex(hex).or_fault("hex")
    let got = match archive.unzip(b) {
      Ok(_) => "ok"
      Err(e) => "err " + e.display()
    }
    if got != want {
      bad.push("unzip: got ${got}, go ${want}")
    }
  }
  if !bad.is_empty() {
    fault("${bad.len()} zip cases differ: ${bad.join("; ")}")
  }
}

test "go's tar truncation table answers as go's reader (task #1685)" {
  let bases = AR_BASES.map(fn(h: Str) -> Bytes { Bytes.from_hex(h).or_fault("hex") })
  var bad: List[Str] = []
  for (label, base, n, want) in AR_TRUNC {
    let data = if base < 0 { b"" } else { bases[base][0..n] }
    os.fs.write("t.tar", data) ?? e => fault("write: ${e}")
    let f = os.fs.open("t.tar") ?? e => fault("open: ${e}")
    let got = ar_trunc(f)
    if got != want {
      bad.push("${label}: got ${got}, go ${want}")
    }
  }
  if !bad.is_empty() {
    fault("${bad.len()} of ${AR_TRUNC.len()} cases differ: ${bad.join("; ")}")
  }
}
`)
	return b.String()
}

// xoStr is s as an Xo string literal.
func xoStr(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\' || r == '$':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, "\\u{%x}", r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// ask runs the reference for one case.
func ask(ref, kind, in string) (string, error) {
	cmd := exec.Command(ref)
	cmd.Stdin = strings.NewReader("0 " + kind + " " + in + "\n")
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("the reference: %v\n%s", err, errb.String())
	}
	sc := bufio.NewScanner(&out)
	sc.Buffer(nil, 1<<24)
	if !sc.Scan() {
		return "", fmt.Errorf("the reference answered nothing")
	}
	f := strings.Fields(sc.Text())
	if len(f) < 2 {
		return "", fmt.Errorf("bad answer line %q", sc.Text())
	}
	b, err := hex.DecodeString(f[1])
	return string(b), err
}

// buildRef builds internal/goref/archive.
func buildRef(root string) (string, error) {
	dir, err := os.MkdirTemp("", "archivegotests-ref-")
	if err != nil {
		return "", err
	}
	bin := filepath.Join(dir, "goref-archive")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = filepath.Join(root, "internal", "goref", "archive")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build internal/goref/archive: %v\n%s", err, out)
	}
	return bin, nil
}

// repoRoot is the checkout's root, found from the working directory.
func repoRoot() (string, error) {
	p, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if b, err := os.ReadFile(filepath.Join(p, "go.mod")); err == nil && strings.Contains(string(b), "module github.com/xo-lang/xo") {
			return p, nil
		}
		up := filepath.Dir(p)
		if up == p {
			return "", fmt.Errorf("no repository root above the working directory")
		}
		p = up
	}
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "archivegotests:", err)
		os.Exit(1)
	}
}
