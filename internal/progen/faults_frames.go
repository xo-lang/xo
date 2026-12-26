package progen

import (
	"fmt"
	"strings"
)

// fltCallbacks are calls that take a closure: the text before the
// expression, the expression with CB where the closure's body starts, and
// its value. names is ["dd", "cccc", "bbbbbb", "aa"].
var fltCallbacks = []struct {
	pre, expr string
	value     int64
	kept      string // an Int read by deferred code, the same after a fault
	keptValue int64
}{
	{"", `names.sort_with(fn(x, y) { CB; x.cmp(y) })[0].len()`, 2, "", 0},
	{"", `names.sort_by(fn(x) { CB; x.len() })[3].len()`, 6, "", 0},
	{"", `names.sort_by_desc(fn(x) { CB; x })[0].len()`, 2, "", 0},
	{"  var ns = names\n", `{ ns.sort_in_place_with(fn(x, y) { CB; y.cmp(x) }); ns[1].len() }`, 4, "names.len()", 4},
	{"  var ns = names\n  ns.push(\"e\")\n", `{ ns.sort_in_place_by(fn(x) { CB; x }); ns[4].len() }`, 1, "names[0].len()", 2},
	{"", `names.filter(fn(x) { CB; x.len() > 3 }).len()`, 2, "", 0},
	{"", `names.map(fn(x) { CB; x + "!" })[2].len()`, 7, "names[2].len()", 6},
	{"", `names.fold("", fn(acc, x) { CB; acc + x }).len()`, 14, "", 0},
	{"", `(if names.any(fn(x) { CB; x == "zz" }) { 1 } else { 0 })`, 0, "", 0},
	{"", `names.group_by(fn(x) { CB; x.len() % 4 }).len()`, 2, "", 0},
	{"", `(names.max_by(fn(x, y) { CB; x.len().cmp(y.len()) }) ?? "").len()`, 6, "", 0},
	{"", `({"k": names}.map(fn(k, v) { CB; v.len() + k.len() }).get("k") ?? 0)`, 5, "", 0},
	{"  var md = {\"k\": names, \"j\": [\"o\"]}\n", `md.update("k", [], fn(var v) { v.push("x"); CB; v.len() })`, 5, "names.len()", 4},
	{"", `(Some(names).map(fn(v) { CB; v.len() }) ?? 0)`, 4, "", 0},
	{"", `names.to_set().filter(fn(x) { CB; x.len() < 4 }).len()`, 2, "", 0},
	{"", `(names.position(fn(x) { CB; x == "aa" }) ?? 9)`, 3, "", 0},
	{"", `names.filter_map(fn(x) { CB; if x.len() > 2 { Some(x + x) } else { None } }).len()`, 2, "", 0},
	{"", `names.dedup_by(fn(x, y) { CB; x.len() == y.len() }).len()`, 4, "", 0},
}

// more writes a frame that calls text in a closure a std function calls, in
// deferred code, beside a channel, in the middle of an update, or under a
// mutex whose poison is then cleared.
func (g *faults) more(text string, tag int64, next fltCall) (body string, do fltCall) {
	par := fltParen(text)
	const cell = "  let cell = Atomic[Int].new(0)\n"
	kind := g.r.Intn(12)
	if g.cancels && (kind == 3 || kind == 4) {
		kind = 7
	}
	switch kind {
	case 0, 1, 2:
		c := fltCallbacks[g.r.Intn(len(fltCallbacks))]
		pre := cell + "  let first = Atomic[Int].new(1)\n  let names = [\"d\", \"cc\", \"bbb\", \"a\"].map(fn(s) { s.repeat(2) })\n" + c.pre
		if c.kept != "" {
			pre += fmt.Sprintf("  defer { note(log, %s) }\n", c.kept)
		}
		// the closure is called an unspecified number of times: the first
		// call alone takes the value
		cb := fmt.Sprintf("if once(first) { cell.set(%s) }", par)
		expr := strings.ReplaceAll(strings.ReplaceAll(c.expr, "; ", "\n    "), "CB", cb)
		return pre + fmt.Sprintf("  let more_%d = %s\n  let r = cell.get().wrapping_add(more_%d)\n", tag, expr, tag), func(a, b int64, log *int64) (int64, string) {
			v, msg := next(a, b, log)
			if c.kept != "" {
				*log = *log*31 + c.keptValue
			}
			return v + c.value, msg
		}
	case 3, 4: // deferred code that faults, and a body that may have already
		fails := g.r.Intn(2) == 0
		body = fmt.Sprintf("  let r = a.wrapping_add(b)\n  defer { note(log, %s) }\n", par)
		if fails {
			body += "  if (a ^ b) % 3 == 0 {\n    fault(\"body ${a}\")\n  }\n"
		}
		return body, func(a, b int64, log *int64) (int64, string) {
			v, msg := next(a, b, log)
			if msg != "" { // the last fault is the one reported
				return 0, msg
			}
			*log = *log*31 + v
			if fails && (a^b)%3 == 0 {
				return 0, fmt.Sprintf("body %d", a)
			}
			return a + b, ""
		}
	case 5: // a sender that faults while the scope receives
		return cell + fmt.Sprintf(`  let ch = Chan[Str].new(cap: %d)
  var got = 0
  scope s {
    s.spawn(fn() {
      defer { ch.close() }
      ch.send("p".repeat(3))
      cell.set(%s)
      ch.send("q${a}")
    })
    while let Some(x) = ch.recv() {
      got += if x.starts_with("p") { 3 } else { 1 }
    }
  }
  let r = cell.get().wrapping_add(got)
`, g.r.Intn(3), par), fltPlus(next, 4)
	case 6: // a receiver that faults while the scope sends
		// the scope's cancellation ends the send, which deferred code is
		// shielded from (core 3.5): no frame calls this one there
		g.cancels = true
		return cell + fmt.Sprintf(`  let ch = Chan[Str].new(cap: %d)
  scope s {
    s.spawn(fn() {
      let one = ch.recv() ?? ""
      cell.set(%s.wrapping_add(one.len()))
      while let Some(_) = ch.recv() {
      }
    })
    for i in 0..4 {
      ch.send("m${i}")
    }
    ch.close()
  }
  let r = cell.get()
`, g.r.Intn(3), "("+text+")"), fltPlus(next, 2)
	case 7, 8, 9:
		return g.halfway(par, next)
	case 10: // the mutex is poisoned, then reset
		return fmt.Sprintf(`  let m = Mutex.new(["k${a}"])
  let caught = task.isolate(fn() -> Int ! () {
    m.with(fn(var c) {
      c.push("w")
      %s
    })
  })
  let again = task.isolate(fn() -> Int ! () { m.with_read(fn(c) { c.len() }) })
  let r = match caught {
    Ok(v) => v.wrapping_add(match again {
      Ok(n) => n
      Err(_) => 100
    })
    Err(_) => {
      note(log, if again.is_err() { 1 } else { 0 })
      m.reset(["r"])
      m.with(fn(var c) {
        c.push("s")
        c.len()
      })
    }
  }
`, text), func(a, b int64, log *int64) (int64, string) {
				v, msg := next(a, b, log)
				if msg != "" {
					*log = *log*31 + 1
					return 2, ""
				}
				return v + 2, ""
			}
	default: // beside heap values not yet in the value they are for
		n := int64(1 + g.r.Intn(9))
		switch g.r.Intn(4) {
		case 0:
			return fmt.Sprintf("  let parts = [(\"x\".repeat(%d), %s, mk(3)), (\"y${a}\", 5, [])]\n  let r = parts[0].1.wrapping_add(parts[0].0.len())\n", n, par), fltPlus(next, n)
		case 1:
			return fmt.Sprintf("  let text = \"${\"x\".repeat(%d)}${%s}${b}\"\n  let r = text.len()\n", n, "same("+text+")"), func(a, b int64, log *int64) (int64, string) {
				v, msg := next(a, b, log)
				return n + int64(len(fmt.Sprint(v))+len(fmt.Sprint(b))), msg
			}
		case 2:
			return fmt.Sprintf("  let r = pack(mk(%d), \"z\".repeat(3), %s, {\"${a}\": [b]})\n", n, par), fltPlus(next, n+4)
		default:
			return fmt.Sprintf("  let made = Some(Box{names: [\"${b}\", \"u\".repeat(%d)], n: %s})\n  let r = match made {\n    Some(x) => x.n.wrapping_add(x.names[1].len())\n    None => 0\n  }\n", n, par), fltPlus(next, n)
		}
	}
}

func fltPlus(next fltCall, n int64) fltCall {
	return func(a, b int64, log *int64) (int64, string) {
		v, msg := next(a, b, log)
		return v + n, msg
	}
}

// halfway faults in the middle of updates of one value, which deferred code
// then reads: what was written before the fault is there, the rest is not.
func (g *faults) halfway(par string, next fltCall) (string, fltCall) {
	digits := func(v int64) int64 { return int64(len(fmt.Sprint(v))) }
	type step struct {
		text    string
		faulted int64               // n + names.len() after a fault
		after   func(v int64) int64 // and without one
		value   func(v int64) int64 // r
		r       string
	}
	steps := []step{
		{"bx.names.push(\"z\")\n  bx.n = " + par, 10, func(v int64) int64 { return v + 3 }, func(v int64) int64 { return v }, "bx.n"},
		{"bx.names[1] = \"z\" + \"${" + "same(" + par + ")" + "}\"", 9, func(int64) int64 { return 9 }, func(v int64) int64 { return 1 + digits(v) }, "bx.names[1].len()"},
		{"bx = Box{names: [bx.names[0], \"${a}\", \"w\"], n: " + par + "}", 9, func(v int64) int64 { return v + 3 }, func(v int64) int64 { return v }, "bx.n"},
		{"bx.names.push(\"${" + "same(" + par + ")" + "}\")", 9, func(int64) int64 { return 10 }, digits, "bx.names[2].len()"},
		{"let old = bx.names\n  bx.names = []\n  bx.n = " + par + "\n  bx.names = old", 7, func(v int64) int64 { return v + 2 }, func(v int64) int64 { return v + 1 }, "bx.n.wrapping_add(bx.names[1].len())"},
		{"bx.names.insert(0, \"i\")\n  bx.n -= 1\n  bx.names.set(0, \"${same(" + par + ")}\")", 9, func(int64) int64 { return 9 }, digits, "bx.names[0].len()"},
	}
	s := steps[g.r.Intn(len(steps))]
	return fmt.Sprintf("  var bx = Box{n: 7, names: [\"p${a}\", \"q\"]}\n  defer { note(log, bx.n.wrapping_add(bx.names.len())) }\n  %s\n  let r = %s\n", s.text, s.r), func(a, b int64, log *int64) (int64, string) {
		v, msg := next(a, b, log)
		if msg != "" {
			*log = *log*31 + s.faulted
			return 0, msg
		}
		*log = *log*31 + s.after(v)
		return s.value(v), ""
	}
}
