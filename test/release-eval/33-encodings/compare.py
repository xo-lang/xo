"""compare.py W [show]: run.sh's comparison of $W/go.txt (Go) and $W/xo.txt
(std), with $W/chunks/bad (faults and hangs, one line per case and tag)
and $W/corpus.txt. Prints BAD, KNOWN, T (per tag family: equal, different,
spec-skipped, known, first different ids) and MISSING lines; with `show`,
the first differences of each family in full.

A difference that matches a known bug's pattern is counted under its slug,
not failed; each pattern is as narrow as the bug (each names its bugs/
directory, bXX until the bug gets its number)."""
import collections
import os
import re
import sys

w = sys.argv[1]
show = len(sys.argv) > 2 and sys.argv[2] == "show"
go, xo = {}, {}
panics = []
notes = collections.Counter()
for path, d in ((w + "/go.txt", go), (w + "/xo.txt", xo)):
    for line in open(path, encoding="utf-8", errors="replace"):
        f = line.split()
        if f and f[0].endswith("NOTE") and d is go:
            notes[f[2]] += 1
            continue
        if f and f[0] == "PANIC":
            panics.append(line.strip())
            continue
        if len(f) < 3 or not f[1].isdigit():
            continue
        d[(f[0], f[1])] = (f[2], f[3] if len(f) > 3 else "")
corpus = [l.split() for l in open(w + "/corpus.txt")]


def text(r):
    if r is None:
        return None
    try:
        return bytes.fromhex(r[1]).decode("utf-8", "replace")
    except ValueError:
        return r[1]


def inp(i):
    return bytes.fromhex(corpus[int(i) - 1][1]) if len(corpus[int(i) - 1]) > 1 else b""


import json


FRAC = re.compile(r"^(\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d|\d\d:\d\d:\d\d)\.(\d+)(.*)$")


def canon_value(v):
    # Go writes a TOML float without a fraction as an integer (1.0 -> 1);
    # a date or time with Go's fraction: at most 9 digits (Go's time has
    # nanoseconds; spec std.md 19 keeps "its RFC 3339 text"), no trailing 0
    if isinstance(v, float) and v.is_integer():
        return int(v)
    if isinstance(v, str):
        m = FRAC.match(v)
        if m:
            f = m.group(2)[:9].rstrip("0")
            return m.group(1) + ("." + f if f else "") + m.group(3)
        return v
    if isinstance(v, list):
        return [canon_value(x) for x in v]
    if isinstance(v, dict):
        return {k: canon_value(x) for k, x in v.items()}
    return v


def canon_json(t):
    try:
        return json.dumps(canon_value(json.loads(t)), sort_keys=True)
    except ValueError:
        return t


# per tag: the text compared (both sides), where the dump is not canonical
def toml_err(t):
    # std/toml's error texts are its own (spec std.md 19); the line is go-toml's
    return t.split(":")[0]


NORM = {"TJ": canon_json}
def any_err(t):
    return "?"


def go_any(fn):
    # a Go text "?" is an error of any text
    return lambda t: t


# per tag: the error text compared
ENORM = {"CK": lambda t: "dup" if t in ("dup", "cbor: duplicate map key") or t.startswith("cbor: found duplicate map key ") else t, "TJ": toml_err, "TD": toml_err, "TS": lambda t: toml_err(t) if t.startswith("syntax") else t}

# ---- documented differences: reason -> rule(tag, id, go result, xo result); skipped ----

INF_NAN = "JSON has no form for inf and nan"


def toml_inf_first(tag, i, g, x):
    # spec std.md 19: "`inf` and `nan` are errors (JSON has no form for
    # them)": std/toml finds one as it reads, before a later syntax error
    # go-toml finds; Go's own inf error is encoding/json's, at the end
    return tag in ("TJ", "TD", "TS") and g[0] == x[0] == "E" and INF_NAN in text(x)


def toml_ref_later_error(tag, i, g, x):
    # go-toml checks a number's range after the document's structure, so a
    # later syntax error is its answer; std/toml's is the earlier number
    t = toml_lines(g, x)
    if tag not in ("TJ", "TD", "TS") or t is None:
        return False
    if t[2] < t[0] and t[3].startswith("bad value"):
        return True
    # a bad value and a repeated key in one inline table: std/toml checks
    # the value first, go-toml the key
    return t[3].startswith("bad value") and "already defined" in t[1] and t[2] - t[0] <= 2


TAG_CONTENT = re.compile(r"^\? cbor: (tag number [0-3] must be followed by|tag number 2 or 3 must be followed by|cannot unmarshal .* into Go value of type time\.Time|cannot set .* for time\.Time)")


def cbor_tag_content(tag, i, g, x):
    # fxamacker's interface decode checks what tags 0 to 3 hold; std/cbor's
    # Value holds any tag on any item ("the model holds the whole format",
    # spec std.md 50), so decode, the duplicate check and decode_with take it
    return fam(tag) in ("CV", "CK", "CO") and g[0] == "E" and x[0] == "O" and bool(TAG_CONTENT.match(text(g)))


def cbor_ref_key(tag, i, g, x):
    # fxamacker's interface decode holds a map in a Go map, so an array,
    # map or tag key is "invalid map key type"; std/cbor's Map holds any key
    return fam(tag) in ("CV", "CK", "CO") and g[0] == "E" and x[0] == "O" and text(g).startswith("? cbor: invalid map key type")


def cbor_data_order(tag, i, g, x):
    # fxamacker refuses tags and indefinite lengths in its well-formedness
    # pass, before the other options, and a map's NaN or infinity key after
    # its value; std/cbor names "the first refused item in data order"
    # (spec std.md 50): both are option errors, of different items
    OPT = ("isn't allowed", "not accepted by protocol", "exceeded max number")
    if fam(tag) != "CO" or g[0] != "E" or x[0] != "E" or not any(k in text(g) for k in OPT):
        return False
    return "not accepted by protocol" in text(x) or "exceeded max number" in text(x) or "isn't allowed" in text(x)


SPEC = [("spec 50 data order", cbor_data_order), ("spec 50 any tag content", cbor_tag_content), ("spec 50 any map key", cbor_ref_key), ("spec 19 inf and nan", toml_inf_first), ("go-toml: a later error first", toml_ref_later_error)]

# ---- known bugs: slug -> rule(tag, id, go result, xo result) ----

xdnote = set()
for line in open(w + "/go.txt", errors="replace"):
    if line.startswith("XDNOTE "):
        xdnote.add(line.split()[1])


def xml_text_before_root(tag, i, g, x):
    # text before the root element, or text and no element: Go's Unmarshal
    # skips it (and says EOF without an element, as the spec does);
    # xml.decode says "xml: text outside the root element"
    return tag == "XD" and i in xdnote and text(x) == "xml: text outside the root element"


TLINE = re.compile(r"^(?:syntax )?line (\d+): (.*)$", re.S)


def toml_lines(g, x):
    a, b = TLINE.match(text(g) or ""), TLINE.match(text(x) or "")
    if not a or not b:
        return None
    return int(a.group(1)), a.group(2), int(b.group(1)), b.group(2)


def toml_dup_line(tag, i, g, x):
    # a key defined twice: std/toml names the line where the second value
    # ends, go-toml (and the spec, "errors with their line") the key's
    t = toml_lines(g, x)
    return tag in ("TJ", "TD", "TS") and t is not None and t[2] > t[0] and ("already defined" in t[1] or "already exists" in t[1]) and "already defined" in t[3]


def toml_eof_line(tag, i, g, x):
    # an error at the end of the text (a string, array or table not
    # closed): std/toml names the line after the last line break
    t = toml_lines(g, x)
    if tag not in ("TJ", "TD", "TS") or t is None:
        return False
    doc = inp(i).decode("utf-8", "replace")
    return t[2] == t[0] + 1 and t[2] == doc.count("\n") + 1


def cbor_self_describe(tag, i, g, x):
    # tag 55799 (self-described CBOR, RFC 8949 3.4.6) around the item: Go's
    # decode into big.Int and time.Time skips it; to_big and to_time don't
    return fam(tag) in ("CB", "CT") and inp(i).startswith(b"\xd9\xd9\xf7") and (text(x) == "none" or "got 55799" in text(x))


TIME_OVERFLOW = re.compile(r"^cbor: cannot unmarshal (positive|negative) integer into Go value of type time\.Time \(")


def cbor_time_text(tag, i, g, x):
    # to_time's error texts are short of Go's: no time.Parse detail, "simple
    # value" for Go's "primitives", no "overflows Go's int64"
    if tag != "CT" or g[0] != "E" or x[0] != "E":
        return False
    a, b = text(g), text(x)
    return (a.startswith(b + ": parsing time") or a.replace("primitives", "simple value") == b or
            (bool(TIME_OVERFLOW.match(a)) and b == "cbor: cannot unmarshal integer into Go value of type time.Time"))


def cbor_time_round(tag, i, g, x):
    # seconds as a float: Go truncates the fraction to nanoseconds, to_time
    # rounds it
    return tag == "CT" and g[0] == x[0] == "O" and abs(int(text(g)) - int(text(x))) == 1


CBOR_WF = ("cbor: unexpected EOF", "cbor: invalid UTF-8 string")


def cbor_opt_order(tag, i, g, x):
    # decode_with: an item refused by an option, then data that is cut short
    # or not UTF-8 later: fxamacker names the option ("the first refused
    # item in data order", spec std.md 50), std/cbor the later error
    return fam(tag) == "CO" and g[0] == x[0] == "E" and not text(g).startswith("?") and (text(x) in CBOR_WF or "additional information" in text(x) or "wrong element type" in text(x) or "chunk is not definite-length" in text(x))


def mime_param_empty(tag, i, g, x):
    # an RFC 2231 value that decodes to bytes that are not UTF-8: the spec
    # drops the parameter ("A value that decodes to bytes that are not UTF-8
    # is dropped"); std/mime keeps it with an empty value
    if fam(tag) != "MT" or g[0] != "O" or x[0] != "O" or "*=" not in inp(i).decode("utf-8", "replace"):
        return False
    if tag == "MT.parse":
        return re.sub(r" \d+:[^ =]*=0:(?= |$)", "", text(x)) == text(g)
    return re.sub(r'; [^ =;]*=""', "", text(x)) == text(g)


def mime_split_utf8(tag, i, g, x):
    # adjacent encoded words that split one UTF-8 sequence: Go joins the
    # words' bytes, std/mime makes each word's bytes text (U+FFFD) first
    return tag == "MW.header" and g[0] == x[0] == "O" and "\ufffd" in text(x) and "\ufffd" not in text(g)


RULES = [
    # see bugs/b85-mime-differences/param-not-utf8-kept
    ("mime-param-not-utf8-kept", mime_param_empty),
    # see bugs/b85-mime-differences/decode-header-split-utf8
    ("mime-decode-header-split-utf8", mime_split_utf8),
    # see bugs/b84-cbor-differences/self-describe-tag
    ("cbor-self-describe-tag", cbor_self_describe),
    # see bugs/b84-cbor-differences/to-time-error-text
    ("cbor-to-time-error-text", cbor_time_text),
    # see bugs/b84-cbor-differences/to-time-float-rounding
    ("cbor-to-time-float-rounding", cbor_time_round),
    # see bugs/b84-cbor-differences/decode-with-error-order
    ("cbor-decode-with-error-order", cbor_opt_order),
    # see bugs/b83-toml-error-line/duplicate-key
    ("toml-error-line-duplicate-key", toml_dup_line),
    # see bugs/b83-toml-error-line/end-of-text
    ("toml-error-line-end-of-text", toml_eof_line),
    # see bugs/b86-xml-decode-text-outside-root
    ("xml-decode-text-outside-root", xml_text_before_root),
]

# known faults: slug -> rule(tag, id, the bad line)
FAULTS = [
    # see bugs/b78-mail-parse-date-utf8-fault
    ("mail-parse-date-utf8-fault", lambda tag, i, line: fam(tag) == "MD" and "splits a UTF-8 sequence at std/mail.xo:234" in line),
]

fam = lambda tag: tag.split(".")[0]
bad = collections.Counter()
badtxt = []
known = collections.Counter()
crashed = set()
if os.path.exists(w + "/chunks/bad"):
    for line in open(w + "/chunks/bad"):
        f = line.split(None, 3)
        if len(f) < 3:
            continue
        i, tag, what = f[0], f[1], f[2]
        crashed.add((tag, i))
        slug = None
        for s, rule in FAULTS:
            if rule(tag, i, line):
                slug = s
                break
        if slug:
            known[slug] += 1
        else:
            bad[tag] += 1
            if len(badtxt) < 6:
                badtxt.append("%s %s %s" % (i, tag, line.strip()[len(i) + len(tag) + 2:][:100]))

crashed_ids = {i for (_, i) in crashed}
fam = lambda tag: tag.split(".")[0]
stats = collections.OrderedDict()
missing = []
known_ids = set()
ONESIDED = {"CE", "CB", "CT"}
def classify(key):
    """what one (tag, id) is: None (not counted), "same", "skip", "differ",
    or a known bug's slug"""
    tag, i = key
    g, x = go.get(key), xo.get(key)
    if key in crashed or (x is None and i in crashed_ids):
        return None
    if g is not None and g[0] == "S":
        return "skip"
    if (g is None or x is None) and (fam(tag), i) in known_ids:
        # a tag written only after the known difference's tag succeeded
        return None
    if g is None and fam(tag) in ONESIDED:
        # written by Go only when its interface decode succeeded (CV
        # compares the verdicts)
        return "skip"
    if g is None or x is None:
        return "differ"
    if g == x:
        return "same"
    if any(rule(tag, i, g, x) for _, rule in SPEC):
        return "skip"
    if tag in NORM and g[0] == x[0] == "O" and NORM[tag](text(g)) == NORM[tag](text(x)):
        return "same"
    if g[0] == x[0] == "E" and text(g).startswith("?"):
        # Go's text is not one std promises (compared as an error)
        return "same"
    if fam(tag) in ENORM and g[0] == x[0] == "E" and ENORM[fam(tag)](text(g)) == ENORM[fam(tag)](text(x)):
        return "same"
    for slug, rule in RULES:
        if rule(tag, i, g, x):
            known_ids.add((fam(tag), i))
            return slug
    return "differ"


for key in sorted(set(go) | set(xo), key=lambda k: (fam(k[0]), int(k[1]), k[0])):
    tag, i = key
    st = stats.setdefault(fam(tag), {"same": 0, "differ": 0, "skip": 0, "known": 0, "ex": []})
    c = classify(key)
    if c is None:
        continue
    if c in ("same", "skip", "differ"):
        st[c] += 1
        if c == "differ" and len(st["ex"]) < 8:
            st["ex"].append("%s:%s" % (i, tag))
    else:
        st["known"] += 1
        known[c] += 1

print("BAD %d %s" % (sum(bad.values()), "; ".join(badtxt)))
print("KNOWN %d %s" % (sum(known.values()), ", ".join("%s=%d" % kv for kv in sorted(known.items()))))
for f, st in stats.items():
    print("T %s %d %d %d %d %s" % (f, st["same"], st["differ"], st["skip"], st["known"], ",".join(st["ex"]) or "-"))
print("NOTE %s" % (", ".join("%s=%d" % kv for kv in sorted(notes.items())) or "-"))
print("PANIC %d %s" % (len(panics), "; ".join(panics[:3])))
if show:
    for f, st in stats.items():
        for ex in st["ex"][:4]:
            i, tag = ex.split(":")
            print("==== %s %s input %r" % (tag, i, inp(i)[:300]))
            print("  go %s %r" % ((go.get((tag, i)) or ("-",))[0], text(go.get((tag, i)))))
            print("  xo %s %r" % ((xo.get((tag, i)) or ("-",))[0], text(xo.get((tag, i)))))
