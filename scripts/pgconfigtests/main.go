// Command pgconfigtests writes the connection-string parity table of
// std/sql's PostgreSQL driver against pgx v5.11.0's pgconn (task #1645):
// the connection strings of pgconn's TestParseConfig, parsed by
// pgconn.ParseConfig through internal/goref/pg (kind config) with the
// environment's PG* variables unset, and by pg.config on the Xo side.
//
//	go run ./scripts/pgconfigtests          # print the block
//	go run ./scripts/pgconfigtests -write   # write it into pg_test.xo
//
// Skipped, with reasons:
//
//	rows whose user is defaulted   pgconn reads the OS user; std/sql reads
//	                               no environment (decision 0278)
//	an empty host entry in a list  pgconn expands it to the platform's
//	                               socket directory (/private/tmp on darwin)
//	an empty host with a port      the same default: pgconn uses the
//	                               socket directory, std/sql uses localhost
//	one port for several hosts     pgconn expands it per host; the test
//	                               expands std/sql's single port the same way
//	servicefile/passfile/cert rows the file keys std/sql refuses
//	TLS-only assertions            sslmode lives in pgconn's TLSConfig,
//	                               not a string field, so it is not compared
//	default, allow and prefer modes pgconn lists a TLS and a plaintext
//	                               fallback per host; std/sql lists each
//	                               host once (its connect tries the modes)
//	min/max_protocol_version rows  pgconn config fields std/sql does not
//	                               declare; their params would not line up
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// cfg is one answered connection string.
type cfg struct {
	DSN      string   `json:"dsn"`
	User     string   `json:"user"`
	Password string   `json:"password"`
	DB       string   `json:"db"`
	Hosts    []string `json:"hosts"`
	Ports    []int    `json:"ports"`
	Params   []string `json:"params"`
}

// dsns are the TestParseConfig connection strings ported: explicit
// user, password, host and database, so no environment or platform
// default is involved.
var dsns = []string{
	"postgres://jack:secret@localhost:5432/mydb?sslmode=disable",
	"postgres://jack:secret@localhost:5432/mydb?sslmode=require",
	"postgres://jack:secret@localhost:5432/mydb?sslmode=verify-ca",
	"postgres://jack:secret@localhost:5432/mydb?sslmode=verify-full",
	"postgres://jack:secret@localhost:5432/mydb?sslmode=disable&application_name=pgxtest&search_path=myschema&connect_timeout=5",
	"postgres://jack@localhost:5432/mydb?sslmode=disable",
	"postgres://jack:secret@localhost/mydb?sslmode=disable",
	"postgresql://jack@localhost:5432/mydb?sslmode=disable",
	"postgresql://jack@127.0.0.1:5433/mydb?sslmode=disable",
	"postgresql://jack@[2001:db8::1]:5433/mydb?sslmode=disable",
	"postgresql://jack@[2001:db8::1]/mydb?sslmode=disable",
	"user=jack password=secret host=localhost port=5432 dbname=mydb sslmode=disable application_name=pgxtest search_path=myschema connect_timeout=5",
	`user=jack\'s password=secret host=localhost port=5432 dbname=mydb sslmode=disable`,
	`user=jack password=sooper\\secret host=localhost port=5432 dbname=mydb sslmode=disable`,
	"user='jack' host='localhost' dbname='mydb' sslmode='disable'",
	`user='jack\'s' host='localhost' dbname='mydb' sslmode='disable'`,
	"user='jack' password='' host='localhost' dbname='mydb' sslmode='disable'",
	"user = 'jack' password = '' host = 'localhost' dbname = 'mydb' sslmode='disable'",
	"postgres://jack:secret@foo,bar,baz/mydb?sslmode=disable",
	"postgres://jack:secret@foo:1,bar:2,baz:3/mydb?sslmode=disable",
	"postgres://jack:secret@foo,bar:5433/mydb?sslmode=disable",
	"user=jack password=secret host=foo,bar,baz port=5432 dbname=mydb sslmode=disable",
	"user=jack password=secret host=foo,bar,baz port=1,2,3 dbname=mydb sslmode=disable",
	"postgres://jack:secret@localhost:5432/mydb?sslmode=disable&target_session_attrs=read-write",
	"postgres://jack:secret@sni.test:5432/mydb?sslmode=require",
	// pgconn v5.11.0's parseURLSettingsCorpus (parse_url_test.go), the
	// libpq URI regression corpus: the success cases whose user is explicit
	// (no OS-user default), so std/sql and pgconn read the same fields.
	"postgresql://uri-user:secret@host:12345/db?sslmode=disable",
	"postgresql://uri-user@host:12345/db?sslmode=disable",
	"postgresql://uri-user@host/db?sslmode=disable",
	"postgresql://uri-user@host:12345/?sslmode=disable",
	"postgresql://uri-user@host/?sslmode=disable",
	"postgresql://host/db?user=uri-user&sslmode=disable",
	"postgresql://host/db?user=uri-user&port=12345&sslmode=disable",
	// pgconn v5.11.0's parse_keyword_value_test.go edge cases, with an
	// explicit user so std/sql reads no environment: backslashes, quotes
	// and whitespace around '='. The rejected rows (an unterminated quoted
	// string, a space inside a keyword) are not here: std/sql wraps the
	// parser's text, so their messages are not compared. Neither is a value
	// that becomes empty (host=\): pgconn expands an empty host to the
	// socket directory, std/sql to localhost.
	`user=jack host='a\\b'`,
	`user=jack host=a\\b`,
	`user=jack host='a\'b'`,
	`user=jack host=a\'b`,
	`user=jack host='a\nb'`,
	`user=jack host=a\nb`,
	`user=jack host=a\ b`,
	`user=jack host=a\`,
	`user=jack host=a\\b\`,
	"user=jack host = localhost",
	"user=jack host =localhost",
	"user=jack host= localhost",
	"user=jack   host\t=\tlocalhost  ",
	// pgconn's parseURLSettingsMultiHostCorpus (libpq's multiple-host
	// extension), with a user and sslmode=disable; the cases with an empty
	// host are left out (pgconn names the socket directory there, std/sql
	// localhost).
	"postgres://h1,h2/db?user=jack&sslmode=disable",
	"postgres://h1,h2:5433/db?user=jack&sslmode=disable",
	"postgres://h1:5433,h2/db?user=jack&sslmode=disable",
	"postgres://h1:1,h2:2,h3:3/db?user=jack&sslmode=disable",
	"postgres://[::1]:5432,[::2]/db?user=jack&sslmode=disable",
	"postgres://h1:1,h2:2/db?port=9&user=jack&sslmode=disable",
}

func main() {
	write := flag.Bool("write", false, "write the block into pg_test.xo")
	flag.Parse()
	root, err := repoRoot()
	check(err)
	ref, err := buildRef(root)
	check(err)
	defer os.RemoveAll(filepath.Dir(ref))
	cfgs := ask(ref)
	out := render(cfgs)
	if *write {
		p := filepath.Join(root, "std", "native", "llrt", "pg_test.xo")
		src, err := os.ReadFile(p)
		check(err)
		s2, err := replaceBlock(string(src), out)
		check(err)
		check(os.WriteFile(p, []byte(s2), 0o644))
		fmt.Fprintf(os.Stderr, "pgconfigtests: wrote %s (%d rows)\n", p, len(cfgs))
		return
	}
	os.Stdout.WriteString(out)
}

// ask runs the reference over every string in one process.
func ask(ref string) []cfg {
	var in bytes.Buffer
	for _, d := range dsns {
		fmt.Fprintf(&in, "0 config %s\n", hex.EncodeToString([]byte(d)))
	}
	cmd := exec.Command(ref)
	cmd.Stdin = &in
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		check(fmt.Errorf("the reference: %v\n%s", err, errb.String()))
	}
	var cfgs []cfg
	sc := bufio.NewScanner(&out)
	sc.Buffer(nil, 64<<20)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 2 {
			continue
		}
		b, err := hex.DecodeString(f[1])
		check(err)
		if strings.HasPrefix(string(b), "ERR:") {
			check(fmt.Errorf("row %d: %s", len(cfgs), string(b)))
		}
		var c cfg
		if err := json.Unmarshal(b, &c); err != nil {
			check(fmt.Errorf("row %d: %v", len(cfgs), err))
		}
		// pgconn lists a host twice for sslmode prefer (its TLS and
		// plaintext fallbacks); std/sql lists it once, so a doubled list
		// collapses to the first of each pair.
		if n := len(c.Hosts); n >= 2 && n%2 == 0 && len(c.Ports) == n {
			doubled := true
			for i := 1; i < n; i += 2 {
				if c.Hosts[i] != c.Hosts[i-1] || c.Ports[i] != c.Ports[i-1] {
					doubled = false
				}
			}
			if doubled {
				var hs []string
				var ps []int
				for i := 0; i < n; i += 2 {
					hs = append(hs, c.Hosts[i])
					ps = append(ps, c.Ports[i])
				}
				c.Hosts, c.Ports = hs, ps
			}
		}
		c.DSN = dsns[len(cfgs)]
		cfgs = append(cfgs, c)
	}
	if len(cfgs) != len(dsns) {
		check(fmt.Errorf("the reference answered %d of %d rows", len(cfgs), len(dsns)))
	}
	return cfgs
}

// begin and end mark the generated block in pg_test.xo.
const (
	begin = "// BEGIN GENERATED scripts/pgconfigtests: pgx v5.11.0 pgconn's TestParseConfig"
	end   = "// END GENERATED scripts/pgconfigtests"
)

// replaceBlock puts out between the markers, appending the block when the
// file has none.
func replaceBlock(src, out string) (string, error) {
	i := strings.Index(src, begin)
	j := strings.Index(src, end)
	if i < 0 || j < i {
		return src + "\n" + begin + "\n" + out + end + "\n", nil
	}
	return src[:i] + begin + "\n" + out + end + src[j+len(end):], nil
}

// render is the generated block.
func render(cfgs []cfg) string {
	var b strings.Builder
	b.WriteString("// Generated by scripts/pgconfigtests from pgx v5.11.0 pgconn's\n")
	b.WriteString("// TestParseConfig (MIT) through internal/goref/pg (kind config), with the\n")
	b.WriteString("// environment's PG* variables unset (std/sql reads no environment).\n")
	b.WriteString("// Skipped, with reasons: rows defaulting the user from the OS user;\n")
	b.WriteString("// an empty host entry (the platform's socket directory); servicefile,\n")
	b.WriteString("// passfile and certificate rows (std/sql refuses file keys); TLS-only\n")
	b.WriteString("// assertions (pgconn's sslmode is a TLSConfig, not a string) and\n")
	b.WriteString("// min/max_protocol_version rows (fields std/sql does not declare).\n")
	b.WriteString("// Do not edit: regenerate with go run ./scripts/pgconfigtests -write\n\n")
	b.WriteString("/// One answered connection string: the fields std/sql's Config declares.\n")
	b.WriteString("struct PgCfg {\n  dsn: Str\n  user: Str\n  password: Str\n  db: Str\n  hosts: List[Str]\n  ports: List[Int]\n  params: List[Str]\n}\n\n")
	b.WriteString("const PG_CONFIG: List[PgCfg] = [\n")
	for _, c := range cfgs {
		var ports []string
		for _, p := range c.Ports {
			ports = append(ports, fmt.Sprintf("%d", p))
		}
		var params []string
		for _, p := range c.Params {
			params = append(params, xoStr(p))
		}
		var hosts []string
		for _, h := range c.Hosts {
			hosts = append(hosts, xoStr(h))
		}
		fmt.Fprintf(&b, "\tPgCfg{dsn: %s, user: %s, password: %s, db: %s, hosts: [%s], ports: [%s], params: [%s]},\n",
			xoStr(c.DSN), xoStr(c.User), xoStr(c.Password), xoStr(c.DB),
			strings.Join(hosts, ", "), strings.Join(ports, ", "), strings.Join(params, ", "))
	}
	b.WriteString("]\n\n")
	b.WriteString(interp)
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

// interp is the generated test.
const interp = `fn pgcfg_params(c: Config) -> List[Str] {
  c.params.map(fn(p) { "${p.0}=${p.1}" }).sort()
}

test "connection strings parse as pgconn's TestParseConfig (task #1645)" {
  for row in PG_CONFIG {
    let c = match config(row.dsn) {
      Ok(c) => c
      Err(e) => fault("${row.dsn}: ${e.display()}")
    }
    expect(c.user) == row.user
    expect(c.password) == row.password
    expect(c.database) == row.db
    expect(c.hosts) == row.hosts
    var got_ports: List[Int] = []
    if c.ports.len() == 1 && row.hosts.len() > 1 {
      // a single port applies to every host (pgconn expands it)
      for _ in row.hosts {
        got_ports.push(c.ports[0])
      }
    } else {
      got_ports = c.ports
    }
    expect(got_ports) == row.ports
    expect(pgcfg_params(c)) == row.params
  }
}
`

// buildRef builds internal/goref/pg.
func buildRef(root string) (string, error) {
	dir, err := os.MkdirTemp("", "pgconfigtests-ref-")
	if err != nil {
		return "", err
	}
	bin := filepath.Join(dir, "goref-pg")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = filepath.Join(root, "internal", "goref", "pg")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build internal/goref/pg: %v\n%s", err, out)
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
		fmt.Fprintln(os.Stderr, "pgconfigtests:", err)
		os.Exit(1)
	}
}
