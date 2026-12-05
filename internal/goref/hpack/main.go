// Package main is the Go reference for std/native/llrt/hpack's property
// test (task #1494): golang.org/x/net/http2/hpack's Decoder and Encoder.
// It reads "ID KIND HEX" lines on stdin and answers one line per ID.
//
// The input bytes are HKIND: a payload of little endian u32 numbers and
// HPACK bytes.
//
//	decode: [limit][maxstr][nblk] then per block [len][bytes]; one
//	  Decoder over the blocks (its dynamic table carries between them;
//	  after an error the rest answer "skip"). Each block answers
//	  "b<i>=ok f1,f2" (a field name:value, both hex) or "b<i>=err".
//	  A block that does not decode whole (a truncated representation,
//	  Close's "truncated headers") is an error, as a fragment's end.
//	encode: [cap][nblk] then per block [nupd] u32 sizes [nf] fields,
//	  each [nlen][vlen][name][value]; answers the hex of every block,
//	  each after its u32 length, as hpack.Encoder writes them.
//	frame: [nfr] then per frame [len][bytes]; one http2.Framer over the
//	  frames, as a connection reads them. Each answers
//	  "f<i>=ok TYPE FLAGS SID DATALEN DEP" (DATALEN a DATA or HEADERS
//	  frame's payload without padding and priority, the header's length
//	  for the others; DEP a HEADERS frame's priority dependency) or
//	  "f<i>=bad" (any error, including the server's processSetting
//	  value rules; a bad frame ends the connection, the rest answer
//	  "skip").
package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/hpack"
)

func le32(b []byte, i int) uint32 { return binary.LittleEndian.Uint32(b[i:]) }

func main() {
	br := bufio.NewReaderSize(os.Stdin, 1<<16)
	bw := bufio.NewWriter(os.Stdout)
	defer bw.Flush()
	for {
		line, err := br.ReadString('\n')
		if len(line) == 0 && err != nil {
			return
		}
		f := strings.Fields(line)
		if len(f) >= 3 {
			kind := f[1]
			b, e := hex.DecodeString(f[2])
			if e != nil {
				fmt.Fprintf(bw, "%s err hex\n", f[0])
			} else if kind == "encode" {
				fmt.Fprintf(bw, "%s %s\n", f[0], encode(b))
			} else if kind == "decode" {
				fmt.Fprintf(bw, "%s %s\n", f[0], decode(b))
			} else if kind == "frame" {
				fmt.Fprintf(bw, "%s %s\n", f[0], frames(b))
			} else {
				fmt.Fprintf(bw, "%s err kind\n", f[0])
			}
		}
		bw.Flush()
	}
}

func decode(b []byte) string {
	if len(b) < 12 {
		return "err layout"
	}
	limit := int(le32(b, 0))
	maxstr := int(le32(b, 4))
	nblk := int(le32(b, 8))
	i := 12
	var sb strings.Builder
	d := hpack.NewDecoder(uint32(limit), nil)
	d.SetMaxStringLength(maxstr)
	stopped := false
	for k := 0; k < nblk; k++ {
		if i+4 > len(b) {
			return "err layout"
		}
		n := int(le32(b, i))
		i += 4
		if i+n > len(b) {
			return "err layout"
		}
		blk := b[i : i+n]
		i += n
		if k > 0 {
			sb.WriteByte(' ')
		}
		if stopped {
			fmt.Fprintf(&sb, "b%d=skip", k)
			continue
		}
		var fs []hpack.HeaderField
		d.SetEmitFunc(func(hf hpack.HeaderField) { fs = append(fs, hf) })
		_, err := d.Write(blk)
		if err == nil {
			err = d.Close()
		}
		if err != nil {
			fmt.Fprintf(&sb, "b%d=err", k)
			stopped = true
			continue
		}
		var parts []string
		for _, hf := range fs {
			parts = append(parts, hex.EncodeToString([]byte(hf.Name))+":"+hex.EncodeToString([]byte(hf.Value)))
		}
		fmt.Fprintf(&sb, "b%d=ok %s", k, strings.Join(parts, ","))
	}
	return sb.String()
}

func encode(b []byte) string {
	if len(b) < 8 {
		return "err layout"
	}
	cap0 := le32(b, 0)
	nblk := int(le32(b, 4))
	i := 8
	var buf bytes.Buffer
	e := hpack.NewEncoder(&buf)
	if cap0 > 0 && cap0 < 4096 {
		e.SetMaxDynamicTableSizeLimit(uint32(cap0))
		e.SetMaxDynamicTableSize(uint32(cap0))
	}
	var out strings.Builder
	for k := 0; k < nblk; k++ {
		if i+4 > len(b) {
			return "err layout"
		}
		nupd := int(le32(b, i))
		i += 4
		for j := 0; j < nupd; j++ {
			if i+4 > len(b) {
				return "err layout"
			}
			e.SetMaxDynamicTableSize(le32(b, i))
			i += 4
		}
		if i+4 > len(b) {
			return "err layout"
		}
		nf := int(le32(b, i))
		i += 4
		buf.Reset()
		for j := 0; j < nf; j++ {
			if i+8 > len(b) {
				return "err layout"
			}
			nn := int(le32(b, i))
			vn := int(le32(b, i+4))
			i += 8
			if i+nn+vn > len(b) {
				return "err layout"
			}
			name := string(b[i : i+nn])
			i += nn
			value := string(b[i : i+vn])
			i += vn
			if err := e.WriteField(hpack.HeaderField{Name: name, Value: value}); err != nil {
				return "err encode"
			}
		}
		var hdr [4]byte
		binary.LittleEndian.PutUint32(hdr[:], uint32(buf.Len()))
		out.Write(hdr[:])
		out.WriteString(buf.String())
	}
	if i != len(b) {
		return "err layout"
	}
	return hex.EncodeToString([]byte(out.String()))
}

// frames reads the frames of one connection with one http2.Framer and
// answers each: "ok TYPE FLAGS SID DATALEN DEP" when ReadFrame (and the
// server's processSetting value rules) accepts it, "bad" otherwise. A
// bad frame is a connection error: the rest answer "skip".
func frames(b []byte) string {
	if len(b) < 4 {
		return "err layout"
	}
	n := int(le32(b, 0))
	i := 4
	var all []byte
	for k := 0; k < n; k++ {
		if i+4 > len(b) {
			return "err layout"
		}
		m := int(le32(b, i))
		i += 4
		if m < 0 || i+m > len(b) {
			return "err layout"
		}
		all = append(all, b[i:i+m]...)
		i += m
	}
	fr := http2.NewFramer(io.Discard, bytes.NewReader(all))
	var sb strings.Builder
	stopped := false
	for k := 0; k < n; k++ {
		if k > 0 {
			sb.WriteByte(' ')
		}
		if stopped {
			fmt.Fprintf(&sb, "f%d=skip", k)
			continue
		}
		f, err := fr.ReadFrame()
		if err != nil {
			var se http2.StreamError
			if errors.As(err, &se) {
				// a stream error: the connection goes on (the Framer's
				// checkFrameOrder state was already updated)
				fmt.Fprintf(&sb, "f%d=bad", k)
				continue
			}
			fmt.Fprintf(&sb, "f%d=bad", k)
			stopped = true
			continue
		}
		if sf, ok := f.(*http2.SettingsFrame); ok && !sf.IsAck() {
			// net/http2 server.go's processSettings: dup or over 100
			// settings are a connection error; processSetting's values
			if sf.HasDuplicates() || sf.NumSettings() > 100 || settingsValueBad(sf) {
				fmt.Fprintf(&sb, "f%d=bad", k)
				stopped = true
				continue
			}
		}
		fmt.Fprintf(&sb, "f%d=%s", k, frameOK(f))
	}
	return sb.String()
}

func frameOK(f http2.Frame) string {
	h := f.Header()
	dl := int(h.Length)
	var dep uint32
	switch g := f.(type) {
	case *http2.DataFrame:
		dl = len(g.Data())
	case *http2.HeadersFrame:
		dl = len(g.HeaderBlockFragment())
		if g.Priority.StreamDep != 0 {
			dep = g.Priority.StreamDep
		}
	}
	return fmt.Sprintf("ok %d %d %d %d %d", uint8(h.Type), uint8(h.Flags), h.StreamID, dl, dep)
}

// settingsValueBad: the checks net/http2's server makes of a SETTINGS
// frame's values (processSetting): ENABLE_PUSH is 0 or 1, INITIAL_WINDOW_SIZE
// is at most 2^31-1, MAX_FRAME_SIZE is in 16384..16777215.
func settingsValueBad(sf *http2.SettingsFrame) bool {
	bad := false
	sf.ForeachSetting(func(s http2.Setting) error {
		switch s.ID {
		case http2.SettingEnablePush:
			if s.Val != 0 && s.Val != 1 {
				bad = true
			}
		case http2.SettingInitialWindowSize:
			if s.Val > 1<<31-1 {
				bad = true
			}
		case http2.SettingMaxFrameSize:
			if s.Val < 16384 || s.Val > 1<<24-1 {
				bad = true
			}
		}
		return nil
	})
	return bad
}
