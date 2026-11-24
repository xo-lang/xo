package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

type Server struct {
	Host string   `toml:"host" json:"host"`
	Port int      `toml:"port" json:"port"`
	Tags []string `toml:"tags" json:"tags"`
	On   bool     `toml:"on" json:"on"`
}

type Conf struct {
	Title   string            `toml:"title" json:"title"`
	N       int               `toml:"n" json:"n"`
	On      bool              `toml:"on" json:"on"`
	List    []int             `toml:"list" json:"list"`
	Names   []string          `toml:"names" json:"names"`
	Owner   Server            `toml:"owner" json:"owner"`
	Servers []Server          `toml:"servers" json:"servers"`
	Labels  map[string]string `toml:"labels" json:"labels"`
	Opt     *string           `toml:"opt" json:"opt"`
	Nested  [][]int           `toml:"nested" json:"nested"`
	Quoted  string            `toml:"quoted key" json:"quoted key"`
}

func terr(err error) string {
	var de *toml.DecodeError
	if errors.As(err, &de) {
		row, _ := de.Position()
		return fmt.Sprintf("line %d: %s", row, strings.TrimPrefix(de.Error(), "toml: "))
	}
	return "line 0: " + strings.TrimPrefix(err.Error(), "toml: ")
}

// tomlJSON is the document as JSON (Unmarshal into a map, then
// encoding/json; compare.py compares the values, keys in any order)
func tomlJSON(s string) (string, error) {
	var m map[string]any
	if err := toml.Unmarshal([]byte(s), &m); err != nil {
		return "", err
	}
	if m == nil {
		m = map[string]any{}
	}
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	if err := e.Encode(m); err != nil {
		return "", fmt.Errorf("json: %v", err)
	}
	return strings.TrimSuffix(b.String(), "\n"), nil
}

func tomlEnc(c Conf, set func(*toml.Encoder)) (string, error) {
	var b bytes.Buffer
	e := toml.NewEncoder(&b)
	set(e)
	err := e.Encode(c)
	return b.String(), err
}

func tomlCase(o *out, in []byte) {
	s := lossy(string(in))
	j, jerr := tomlJSON(s)
	if o.on("TJ") {
		if jerr != nil {
			o.bad("TJ", terr(jerr))
		} else {
			o.ok("TJ", j)
		}
	}
	if o.on("TD") {
		// spec std.md 19: "The document decoded into T by the rules of
		// json.decode": the document's JSON (go-toml), then
		// encoding/json into the struct; a document that is not TOML
		// is TomlErr, where go-toml's struct decode skips the values of
		// keys the struct does not have. Labels as Xo's Map default
		// (`{}`): an empty map, not nil.
		c := Conf{Labels: map[string]string{}}
		var err error
		if jerr == nil {
			err = json.Unmarshal([]byte(j), &c)
		}
		switch {
		case jerr != nil:
			o.bad("TD", "syntax "+terr(jerr))
		case err != nil:
			o.bad("TD", "value")
		default:
			for _, p := range []struct {
				tag string
				set func(*toml.Encoder)
			}{
				{"TD", func(*toml.Encoder) {}},
				{"TD.inline", func(e *toml.Encoder) { e.SetTablesInline(true) }},
				{"TD.multi", func(e *toml.Encoder) { e.SetArraysMultiline(true).SetIndentTables(true).SetIndentSymbol("\t") }},
			} {
				t, err := tomlEnc(c, p.set)
				if err != nil {
					o.bad(p.tag, "encode "+terr(err))
				} else {
					o.ok(p.tag, t)
				}
			}
		}
	}
	if o.on("TS") {
		// the keys go-toml's strict decode finds; values as TD decodes them
		c := Conf{Labels: map[string]string{}}
		err := toml.NewDecoder(strings.NewReader(s)).DisallowUnknownFields().Decode(&c)
		var se *toml.StrictMissingError
		var verr error
		if jerr == nil {
			c2 := Conf{Labels: map[string]string{}}
			verr = json.Unmarshal([]byte(j), &c2)
		}
		switch {
		case jerr != nil:
			o.bad("TS", "syntax "+terr(jerr))
		case verr != nil:
			o.bad("TS", "value")
		case err == nil:
			o.ok("TS", "ok")
		case errors.As(err, &se):
			var t strings.Builder
			t.WriteString(se.Error() + "\n")
			for _, e := range se.Errors {
				row, col := e.Position()
				msg := strings.TrimPrefix(e.Error(), "toml: ")
				key := strings.Join(e.Key(), ".")
				// StrictErr's display (spec std.md 19): `toml: line 3: unknown field server.port`
				disp := fmt.Sprintf("toml: line %d: %s %s", row, msg, key)
				t.WriteString(fmt.Sprintf("%d:%d %s %s %s\n%s\n---\n", row, col, key, q(msg), q(disp), e.String()))
			}
			o.bad("TS", t.String())
		default:
			o.bad("TS", "value")
		}
	}
}
