// Command gennorm prints the Unicode normalization tables of std/norm from
// golang.org/x/text/unicode/norm (Unicode 15.0.0 for the go1.26 build): the
// full canonical and compatibility decompositions, the combining classes and
// the primary composition pairs, derived through the package's public API.
// Usage: GOFLAGS=-mod=mod GOPROXY=off go run . [stats]
package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

func lit(b []byte) string {
	var w strings.Builder
	w.WriteString(`b"`)
	for _, c := range b {
		fmt.Fprintf(&w, `\x%02x`, c)
	}
	w.WriteString(`"`)
	return w.String()
}

func varint(b []byte, v int) []byte {
	for v >= 0x80 {
		b = append(b, byte(v&0x7f|0x80))
		v >>= 7
	}
	return append(b, byte(v))
}

func zigzag(d int) int {
	if d < 0 {
		return -2*d - 1
	}
	return 2 * d
}

// decomps packs the sorted (key, runes) as 7 byte records: the first rune (3
// bytes), a byte (bit 7 set: a run of consecutive runes whose decomposition
// is one rune each at the same delta from the rune, the low bits the length
// minus one; else the low bits the count of runes of the decomposition) and
// 3 bytes of data (the zigzag delta of a run, else the position of the varint
// coded runes in the pool).
func decomps(keys, offs, runes []int) (recs, pool []byte) {
	for i := 0; i < len(keys); {
		k := keys[i]
		n := offs[i+1] - offs[i]
		if n == 1 {
			d := runes[offs[i]] - k
			j := i
			for j+1 < len(keys) && j+1-i < 127 && keys[j+1] == keys[j]+1 && offs[j+2]-offs[j+1] == 1 && runes[offs[j+1]]-keys[j+1] == d {
				j++
			}
			if j > i {
				z := zigzag(d)
				recs = append(recs, byte(k), byte(k>>8), byte(k>>16), byte(0x80|(j-i)), byte(z), byte(z>>8), byte(z>>16))
				i = j + 1
				continue
			}
		}
		pos := len(pool)
		for _, r := range runes[offs[i]:offs[i+1]] {
			pool = varint(pool, r)
		}
		recs = append(recs, byte(k), byte(k>>8), byte(k>>16), byte(n), byte(pos), byte(pos>>8), byte(pos>>16))
		i++
	}
	return
}

// ssProps is x/text's stream-safe count of r (UAX #15 section 13, its
// nLeadingNonStarters and nTrailingNonStarters, not exported): found by
// where NFD puts U+034F after runs of U+0301. One set of counts serves every
// form (checked against NFKD for every rune, 2026-11-14).
func ssProps(r rune) (lead, trail int) {
	cgj := func(s string) bool { return strings.Contains(norm.NFD.String(s), "\u034f") }
	minK := func(pred func(int) bool) int {
		lo, hi := 0, 31
		for lo < hi {
			m := (lo + hi) / 2
			if pred(m) {
				hi = m
			} else {
				lo = m + 1
			}
		}
		return lo
	}
	rs := string(r)
	lead = 31 - minK(func(k int) bool { return k <= 30 && cgj("a"+strings.Repeat("\u0301", k)+rs) })
	if lead > 0 {
		return lead, lead
	}
	return 0, 31 - minK(func(k int) bool { return k <= 30 && cgj(rs+strings.Repeat("\u0301", k)) })
}

func main() {
	path := os.Args[1]
	var ck, co, cr, kk, ko, kr, cc, pk, pv []int
	var uc, uk []int
	add := func(u []int, r int) []int {
		if n := len(u); n >= 2 && u[n-1] == r-1 {
			u[n-1] = r
			return u
		}
		return append(u, r, r)
	}
	for r := rune(0); r <= 0x10FFFF; r++ {
		if r >= 0xD800 && r <= 0xDFFF || (r >= 0xAC00 && r <= 0xD7A3) {
			continue
		}
		s := string(r)
		if r >= 0xC0 {
			// a rune with a leading stream-safe count is unstable too, so
			// std/norm counts only within a run (U+FF9E and U+FF9F are
			// NFC's own and count; flush_run)
			lead := 0
			if norm.NFKD.String(s) != s || norm.NFD.PropertiesString(s).CCC() != 0 {
				lead, _ = ssProps(r)
			}
			if norm.NFC.String(s) != s || !norm.NFC.PropertiesString(s).BoundaryBefore() || lead > 0 {
				uc = add(uc, int(r))
			}
			if norm.NFKC.String(s) != s || !norm.NFKC.PropertiesString(s).BoundaryBefore() || lead > 0 {
				uk = add(uk, int(r))
			}
		}
		d := norm.NFD.String(s)
		k := norm.NFKD.String(s)
		if d != s {
			ck = append(ck, int(r))
			co = append(co, len(cr))
			for _, x := range d {
				cr = append(cr, int(x))
			}
			rs := []rune(d)
			if len(rs) >= 2 {
				a := norm.NFC.String(string(rs[:len(rs)-1]))
				b := rs[len(rs)-1]
				if utf8.RuneCountInString(a) == 1 && norm.NFC.String(a+string(b)) == s {
					pk = append(pk, int([]rune(a)[0])<<21|int(b))
					pv = append(pv, int(r))
				}
			}
		}
		if k != d {
			kk = append(kk, int(r))
			ko = append(ko, len(kr))
			for _, x := range k {
				kr = append(kr, int(x))
			}
		}
		if c := int(norm.NFD.PropertiesString(s).CCC()); c != 0 {
			n := len(cc)
			if n >= 3 && cc[n-1] == c && cc[n-2] == int(r)-1 {
				cc[n-2] = int(r)
			} else {
				cc = append(cc, int(r), int(r), c)
			}
		}
	}
	co = append(co, len(cr))
	ko = append(ko, len(kr))
	idx := make([]int, len(pk))
	for i := range idx {
		idx[i] = i
	}
	sort.Slice(idx, func(a, b int) bool { return pk[idx[a]] < pk[idx[b]] })
	pk2, pv2 := make([]int, len(pk)), make([]int, len(pk))
	for n, i := range idx {
		pk2[n], pv2[n] = pk[i], pv[i]
	}
	pk, pv = pk2, pv2
	var w strings.Builder
	fmt.Fprintf(&w, "// Unicode %s, from golang.org/x/text/unicode/norm (scripts/gennorm): %d canonical and %d compatibility decompositions, %d combining class ranges, %d composition pairs.\n", norm.Version, len(ck), len(kk), len(cc)/3, len(pk))
	w.WriteString("const UNICODE_VERSION: Str = \"" + norm.Version + "\"\n\n")
	cr7, cp := decomps(ck, co, cr)
	kr7, kp := decomps(kk, ko, kr)
	var ccb []byte
	for i := 0; i < len(cc); i += 3 {
		ccb = append(ccb, byte(cc[i]), byte(cc[i]>>8), byte(cc[i]>>16), byte(cc[i+1]), byte(cc[i+1]>>8), byte(cc[i+1]>>16), byte(cc[i+2]))
	}
	var cmb []byte
	for i, k := range pk {
		v := pv[i]
		cmb = append(cmb, byte(k), byte(k>>8), byte(k>>16), byte(k>>24), byte(k>>32), byte(k>>40), byte(v), byte(v>>8), byte(v>>16))
	}
	w.WriteString("/// Runes with a canonical decomposition, ascending, 7 bytes each (the layout of `decomps` in scripts/gennorm): a rune or a run of runes with their full decompositions (NFD), the runes of the others in CANON_POOL. Hangul syllables are algorithmic.\nconst CANON: Bytes = " + lit(cr7) + "\n\n")
	w.WriteString("/// The runes of the decompositions of CANON, each a varint.\nconst CANON_POOL: Bytes = " + lit(cp) + "\n\n")
	w.WriteString("/// Runes whose full compatibility decomposition (NFKD) differs from their NFD, as CANON.\nconst COMPAT: Bytes = " + lit(kr7) + "\n\n")
	w.WriteString("/// The runes of the decompositions of COMPAT, each a varint.\nconst COMPAT_POOL: Bytes = " + lit(kp) + "\n\n")
	idx16 := func(v int) []byte { return []byte{byte(v), byte(v >> 8)} }
	rd3 := func(b []byte, p int) int { return int(b[p]) | int(b[p+1])<<8 | int(b[p+2])<<16 }
	// blockIdx[b]: the last record with its first rune at or before b*64 (0 if none), for b up to 0x3000/64
	blockIdx := func(recs []byte) []byte {
		var out []byte
		n := len(recs) / 7
		for b := 0; b <= 0x3000/64; b++ {
			last := 0
			for i := 0; i < n; i++ {
				if rd3(recs, 7*i) <= b*64 {
					last = i
				}
			}
			out = append(out, idx16(last)...)
		}
		return out
	}
	// compIdx[a]: the first composition pair whose first rune is at least a, for a up to 0x400
	var compIdx []byte
	for a := 0; a <= 0x400; a++ {
		first := len(pk)
		for i, k := range pk {
			if k>>21 >= a {
				first = i
				break
			}
		}
		compIdx = append(compIdx, idx16(first)...)
	}
	// ranges of runes from U+C0 whose NFC (NFKC) form is not themselves or that combine backward, as 4 byte records: first rune (3 bytes) and the length minus one
	unst := func(u []int) []byte {
		var out []byte
		for i := 0; i < len(u); i += 2 {
			for a := u[i]; a <= u[i+1]; {
				n := u[i+1] - a
				if n > 255 {
					n = 255
				}
				out = append(out, byte(a), byte(a>>8), byte(a>>16), byte(n))
				a += n + 1
			}
		}
		return out
	}
	w.WriteString("/// Runes from U+C0 on that NFC can change or reorder, or that combine with a rune before them, as 4 byte records ascending: the first rune (3 bytes) and the length minus one. Text of all other runes is its own NFC.\nconst NFC_UNSTABLE: Bytes = " + lit(unst(uc)) + "\n\n")
	w.WriteString("/// The same for NFKC.\nconst NFKC_UNSTABLE: Bytes = " + lit(unst(uk)) + "\n\n")
	// uidx: per block of 256 runes up to U+20000 (and one more), the first
	// 4 byte record that ends at or after the block's first rune, so
	// unstable reads the few records of one block, not a binary search
	uidx := func(recs []byte) []byte {
		var out []byte
		n := len(recs) / 4
		for blk := 0; blk <= 0x200; blk++ {
			first := n
			for i := 0; i < n; i++ {
				st := int(recs[4*i]) | int(recs[4*i+1])<<8 | int(recs[4*i+2])<<16
				if st+int(recs[4*i+3]) >= blk<<8 {
					first = i
					break
				}
			}
			out = append(out, idx16(first)...)
		}
		return out
	}
	w.WriteString("/// Per block of 256 runes up to U+20000 (and one more), 2 bytes: the first record of NFC_UNSTABLE that ends at or after the block's first rune.\nconst NFC_UIDX: Bytes = " + lit(uidx(unst(uc))) + "\n\n")
	w.WriteString("/// The same for NFKC_UNSTABLE.\nconst NFKC_UIDX: Bytes = " + lit(uidx(unst(uk))) + "\n\n")
	w.WriteString("/// Per block of 64 runes up to U+3000 (and one more), 2 bytes: the last record of CANON that starts at or before the block's first rune, to bound the search.\nconst CANON_IDX: Bytes = " + lit(blockIdx(cr7)) + "\n\n")
	w.WriteString("/// The same for COMPAT.\nconst COMPAT_IDX: Bytes = " + lit(blockIdx(kr7)) + "\n\n")
	w.WriteString("/// Per first rune up to U+400 (and one more), 2 bytes: the first record of COMP whose first rune is at least that.\nconst COMP_IDX: Bytes = " + lit(compIdx) + "\n\n")
	w.WriteString("/// Canonical combining classes as 7 byte records, ascending: the first rune (3 bytes), the last rune (3 bytes), the class.\nconst CCC: Bytes = " + lit(ccb) + "\n\n")
	w.WriteString("/// Primary composition pairs, ascending by first * 2**21 + second, 9 bytes each: that key (6 bytes) and the rune it composes to (3 bytes).\nconst COMP: Bytes = " + lit(cmb) + "\n\n")
	// stream-safe counts (Hangul syllables and Jamo V and T are arithmetic
	// in std/norm), as ranges of runes with the same counts
	type ssr struct {
		lo, hi rune
		v      int
	}
	var ss []ssr
	for r := rune(0xA0); r <= 0x10FFFF; r++ {
		if r >= 0xD800 && r <= 0xDFFF || (r >= 0xAC00 && r <= 0xD7A3) || (r >= 0x1161 && r <= 0x1175) || (r >= 0x11A8 && r <= 0x11C2) {
			continue
		}
		s := string(r)
		// a rune no form changes, of class 0, that starts a composition
		// counts nothing; one that combines backward (U+0B57, U+11930)
		// leads with one non-starter in x/text's count though its class is
		// 0 (TestNormFuzz seed 59, 2026-11-14), so it is measured
		if norm.NFKD.String(s) == s && norm.NFD.PropertiesString(s).CCC() == 0 && norm.NFC.PropertiesString(s).BoundaryBefore() && norm.NFKC.PropertiesString(s).BoundaryBefore() {
			continue
		}
		l, t := ssProps(r)
		if l == 0 && t == 0 {
			continue
		}
		v := l<<4 | t
		if n := len(ss); n > 0 && ss[n-1].hi+1 == r && ss[n-1].v == v && r-ss[n-1].lo < 255 {
			ss[n-1].hi = r
			continue
		}
		ss = append(ss, ssr{r, r, v})
	}
	// std/norm's flush_run counts only a run longer than 20 bytes, sound
	// while no rune leads with more than 2 non-starters or trails more
	// than 3 (a run of 20 bytes then reaches at most 21, under 30)
	for _, g := range ss {
		if g.v>>4 > 2 || g.v&15 > 3 {
			panic(fmt.Sprintf("gennorm: U+%04X leads %d or trails %d non-starters; std/norm flush_run's 20 byte shortcut assumes at most 2 and 3", g.lo, g.v>>4, g.v&15))
		}
	}
	var ssb, ssIdx []byte
	for _, g := range ss {
		ssb = append(ssb, byte(g.lo), byte(g.lo>>8), byte(g.lo>>16), byte(g.hi-g.lo), byte(g.v))
	}
	for blk := 0; blk <= 0x200; blk++ {
		first := len(ss)
		for i, g := range ss {
			if int(g.hi) >= blk<<8 {
				first = i
				break
			}
		}
		ssIdx = append(ssIdx, idx16(first)...)
	}
	w.WriteString("/// Stream-safe counts (UAX #15 section 13, x/text's nLeadingNonStarters and nTrailingNonStarters) of the runes from U+A0 that have any, but Hangul syllables and Jamo V and T, as 5 byte records ascending: the first rune (3 bytes), the length minus one, and the leading count times 16 plus the trailing count.\nconst STREAM_SAFE: Bytes = " + lit(ssb) + "\n\n")
	w.WriteString("/// Per block of 256 runes up to U+20000 (and one more), 2 bytes: the first record of STREAM_SAFE that ends at or after the block's first rune.\nconst SS_IDX: Bytes = " + lit(ssIdx) + "\n\n")
	// property records: runes whose x/text Properties differ from an inert
	// starter (flags: 1 BoundaryBefore, 2 BoundaryAfter, 4 NFC/NFKC quick
	// check yes, 8 NFD/NFKD quick check yes; default 15), 7 bytes each:
	// the rune (3 bytes), flags, CCC, LeadCCC, TrailCCC
	props := func(compat bool) ([]byte, []byte) {
		var recs []byte
		for r := rune(0); r <= 0x10FFFF; r++ {
			if r >= 0xD800 && r <= 0xDFFF {
				continue
			}
			s := string(r)
			var p norm.Properties
			if compat {
				p = norm.NFKC.PropertiesString(s)
			} else {
				p = norm.NFC.PropertiesString(s)
			}
			yesC := false
			yesD := false
			if compat {
				yesC = norm.NFKC.QuickSpan([]byte(s)) == len(s)
				yesD = norm.NFKD.QuickSpan([]byte(s)) == len(s)
			} else {
				yesC = norm.NFC.QuickSpan([]byte(s)) == len(s)
				yesD = norm.NFD.QuickSpan([]byte(s)) == len(s)
			}
			flags := 0
			if p.BoundaryBefore() {
				flags |= 1
			}
			if p.BoundaryAfter() {
				flags |= 2
			}
			if yesC {
				flags |= 4
			}
			if yesD {
				flags |= 8
			}
			// a rune that can be its own first rune's decomposition has
			// Len(Decomposition)>0; check the raw table byte through the
			// public method (Hangul returns nil there)
			hasDecomp := len(p.Decomposition()) > 0
			if flags == 15 && p.CCC() == 0 && p.LeadCCC() == 0 && p.TrailCCC() == 0 && !hasDecomp && p.Size() == utf8.RuneLen(r) {
				continue
			}
			recs = append(recs, byte(r), byte(r>>8), byte(r>>16), byte(flags), p.CCC(), p.LeadCCC(), p.TrailCCC())
		}
		var idx []byte
		n := len(recs) / 7
		for blk := 0; blk <= 0x1100; blk++ {
			first := n
			for i := 0; i < n; i++ {
				r := int(recs[7*i]) | int(recs[7*i+1])<<8 | int(recs[7*i+2])<<16
				if r >= blk<<8 {
					first = i
					break
				}
			}
			idx = append(idx, idx16(first)...)
		}
		return recs, idx
	}
	nrc, nridx := props(false)
	krc, kridx := props(true)
	w.WriteString("/// Properties of runes whose canonical-data Properties differ from an inert starter: 7 byte records ascending: the rune (3 bytes), flags (1 BoundaryBefore, 2 BoundaryAfter, 4 quick check NFC yes, 8 quick check NFD yes; 15 for an inert starter), CCC, LeadCCC, TrailCCC (scripts/gennorm).\nconst PROPS_NFC: Bytes = " + lit(nrc) + "\n\n")
	w.WriteString("/// Per block of 256 runes up to U+110000, 2 bytes: the first record of PROPS_NFC with its rune at or after the block's first rune.\nconst PROPS_NFC_IDX: Bytes = " + lit(nridx) + "\n\n")
	w.WriteString("/// Properties of runes whose compatibility-data Properties differ from an inert starter, as PROPS_NFC (quick check NFKC and NFKD).\nconst PROPS_NFKC: Bytes = " + lit(krc) + "\n\n")
	w.WriteString("/// The same index for PROPS_NFKC.\nconst PROPS_NFKC_IDX: Bytes = " + lit(kridx) + "\n\n")
	b, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	src := string(b)
	i := strings.Index(src, "// BEGIN GENERATED\n")
	j := strings.Index(src, "// END GENERATED\n")
	if i < 0 || j < 0 {
		panic("markers missing")
	}
	out := src[:i] + "// BEGIN GENERATED\n" + w.String() + src[j:]
	if err := os.WriteFile(path, []byte(out), 0o644); err != nil {
		panic(err)
	}
}
