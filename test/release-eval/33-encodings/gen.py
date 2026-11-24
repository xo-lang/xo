"""gen.py OUT [N]: the corpus of tests/33-encodings, one case a line,
`KIND HEX` (the hex of the input bytes), seeded (33) so every run is the
same. N (default 1000) scales every kind. For each kind: generated valid
inputs, then deterministic mutations of them (bytes dropped, repeated,
replaced by a byte or a token that matters to the format, cut short)."""
import random
import sys

out_path = sys.argv[1]
N = int(sys.argv[2]) if len(sys.argv) > 2 else 1000
R = random.Random(33)
cases = []


def add(kind, data):
    if isinstance(data, str):
        data = data.encode("utf-8", "surrogatepass")
    cases.append("%s %s" % (kind, data.hex()))


def mutate(data, tokens, n=None):
    """1 to 3 edits of data: delete, duplicate, replace a byte, insert a token, cut."""
    b = bytearray(data)
    for _ in range(n or R.randint(1, 3)):
        op = R.randrange(6)
        i = R.randint(0, len(b))
        if op == 0 and b:
            j = min(len(b), i + R.randint(1, 4))
            del b[i:j]
        elif op == 1 and b:
            j = min(len(b), i + R.randint(1, 8))
            b[i:i] = b[i:j]
        elif op == 2 and b:
            b[min(i, len(b) - 1)] = R.randrange(256)
        elif op == 3 or not b:
            t = R.choice(tokens)
            b[i:i] = t if isinstance(t, bytes) else t.encode()
        elif op == 4:
            b = b[:i]
        else:
            t = R.choice(tokens)
            j = min(len(b), i + R.randint(1, 3))
            b[i:j] = t if isinstance(t, bytes) else t.encode()
    return bytes(b)


def rbytes(n):
    return bytes(R.randrange(256) for _ in range(n))


# ---- base64 and base32 ----

import base64 as pyb64

B64_TOK = ["=", "==", "\n", "\r\n", "\r", " ", "+", "/", "-", "_", "A", "@", "é", "\t", "===", "AA=", "Zm9v"]
for _ in range(N):
    data = rbytes(R.choice([0, 1, 2, 3, 4, 5, 6, 7, 8, 15, 16, 31, 48, 57]))
    e = R.randrange(4)
    s = [pyb64.b64encode, pyb64.urlsafe_b64encode][e % 2](data).decode()
    if e >= 2:
        s = s.rstrip("=")
    if R.random() < 0.2:
        # line breaks anywhere
        for _ in range(R.randint(1, 3)):
            i = R.randint(0, len(s))
            s = s[:i] + R.choice(["\n", "\r\n", "\r"]) + s[i:]
    if R.random() < 0.15 and s:
        # unused tail bits set (Strict refuses)
        t = s.rstrip("=")
        if t:
            last = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
            s = t[:-1] + R.choice(last) + s[len(t):]
    add("b64", s)
    add("b64", mutate(s.encode(), B64_TOK))
B32_TOK = ["=", "======", "\n", "\r\n", "\r", "0", "1", "8", "9", "W", "Z", "@", "é", " ", "A", "V"]
for _ in range(N):
    data = rbytes(R.choice([0, 1, 2, 3, 4, 5, 6, 9, 10, 16, 23]))
    hexa = R.random() < 0.5
    s = pyb64.b32encode(data).decode()
    if hexa:
        s = s.translate(str.maketrans("ABCDEFGHIJKLMNOPQRSTUVWXYZ234567", "0123456789ABCDEFGHIJKLMNOPQRSTUV"))
    if R.random() < 0.4:
        s = s.rstrip("=")
    if R.random() < 0.3:
        s = s.lower() if R.random() < 0.3 else s
        z = "ybndrfg8ejkmcpqxot1uwisza345h769"
        std = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567"
        if R.random() < 0.5:
            s = "".join(z[std.index(c)] if c in std else ("@" if c == "=" else c) for c in s)
    if R.random() < 0.2:
        for _ in range(R.randint(1, 3)):
            i = R.randint(0, len(s))
            s = s[:i] + R.choice(["\n", "\r\n", "\r"]) + s[i:]
    add("b32", s)
    add("b32", mutate(s.encode(), B32_TOK))

# ---- csv ----

CSV_POOL = ["a", "b", "xyz", "1", "", " ", "  lead", ",", ";", "|", "\t", '"', '""', "\n", "\r\n", "\r", "#", "é", " ", " ", "\\.", "日本", "x y", "'", "　"]
CSV_TOK = [",", '"', '""', "\n", "\r", "\r\n", " ", "#", ";", "|", "\t", "é", '" ', ' "', b"\x82", b"\xe9", b"\xff\xfe", "\x00", " "]


def csv_field(sep):
    f = "".join(R.choice(CSV_POOL) for _ in range(R.randint(0, 3)))
    if any(c in f for c in [sep, '"', "\n", "\r"]) or R.random() < 0.2:
        return '"' + f.replace('"', '""') + '"'
    return f


for _ in range(N):
    sep = R.choice([",", ",", ";", "\t", "é", "|"])
    rows = []
    nf = R.randint(1, 4)
    for _ in range(R.randint(1, 5)):
        k = nf if R.random() < 0.8 else R.randint(1, 5)
        rows.append(sep.join(csv_field(sep) for _ in range(k)))
    if R.random() < 0.2:
        rows.insert(R.randint(0, len(rows)), R.choice(["# comment", "; note", "", "#,x"]))
    eol = R.choice(["\n", "\r\n"])
    text = eol.join(rows) + (eol if R.random() < 0.7 else "")
    add("csv", text)
    add("csv", mutate(text.encode(), CSV_TOK))
for _ in range(N // 4):
    sep = R.choice([",", ";"])
    text = "\n".join(sep.join(csv_field(sep) for _ in range(3)) for _ in range(R.randint(1, 4))) + "\n"
    add("csvr", mutate(text.encode(), CSV_TOK, R.randint(0, 3)) if R.random() < 0.7 else text)
# the 0.55.0 repro: `"x""\x82"` read from a file and written back
add("csvr", b'"x""\x82"')
add("csvr", b'a,\xff\n"b\xc3",c\n')
for _ in range(N // 2):
    rows = []
    for _ in range(R.randint(1, 4)):
        rows.append("\x1f".join("".join(R.choice(CSV_POOL + ["\x00", "\\.", " "]) for _ in range(R.randint(0, 3))) for _ in range(R.randint(1, 4))))
    add("csvw", "\x1e".join(rows))

# ---- mail ----

NAMES = ["Ann Lee", "Bob", '"Q. Public"', '"quote\\"d"', "=?utf-8?q?J=C3=B6rg?=", "=?iso-8859-1?q?J=F6rg?=", "=?utf-8?b?SsO2cmc=?=",
         "=?us-ascii?q?plain?=", "=?koi8-r?q?x?=", "Jörg", "", "a.b", "First Last Jr.", "(comment)", "=?utf-8?q?a_b?= =?utf-8?q?c?="]
LOCALS = ["ann", "a.b", "first.last", '"quoted local"', '"a@b"', "x+tag", "~user", "Ü", "a..b", ".a", "a.", "#!$%&'*+-/=?^_`{|}~"]
DOMAINS = ["example.com", "x.y", "[127.0.0.1]", "[IPv6:::1]", "[::1]", "localhost", "ex-ample.org", "a", "例え.jp", "[300.1.1.1]"]
MAIL_TOK = ["<", ">", "@", ",", ";", ":", '"', "(", ")", "\\", " ", "\t", "\r\n", "=?", "?=", ".", "[", "]", "é", "\x00"]


def address():
    a = R.choice(LOCALS) + "@" + R.choice(DOMAINS)
    n = R.choice(NAMES)
    form = R.randrange(4)
    if form == 0:
        return a
    if form == 1:
        return "%s <%s>" % (n, a)
    if form == 2:
        return "%s (%s)" % (a, R.choice(["Ann", "nested (x) c", "=?utf-8?q?C=C3=A9?=", ""]))
    return "<%s>" % a


for _ in range(N):
    if R.random() < 0.15:
        s = "%s: %s;" % (R.choice(["team", "undisclosed-recipients", "Grp"]), ", ".join(address() for _ in range(R.randint(0, 3))))
    else:
        s = ", ".join(address() for _ in range(R.randint(1, 3)))
    add("maddr", s)
    add("maddr", mutate(s.encode(), MAIL_TOK))

DAYS = ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"]
MONTHS = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"]
ZONES = ["+0000", "-0700", "+0530", "+1400", "-1200", "GMT", "UT", "UTC", "EST", "PDT", "Z", "+9999", "MST", "CEST"]
DATE_TOK = [" ", "  ", ",", ":", "(", ")", "(comment)", "-", "+", "0", "9", "\t", "\r\n ", "GMT"]
for _ in range(N):
    y = R.choice([R.randint(1970, 2030), R.randint(0, 99), R.randint(1600, 1700), R.randint(2200, 2300), R.randint(1, 9999), 99999])
    d = R.randint(1, 31) if R.random() < 0.9 else R.randint(0, 40)
    s = "%s%d %s %d %02d:%02d%s %s" % (
        (R.choice(DAYS) + ", ") if R.random() < 0.6 else "", d, R.choice(MONTHS), y,
        R.randint(0, 23) if R.random() < 0.9 else R.randint(0, 30), R.randint(0, 59),
        (":%02d" % R.randint(0, 60)) if R.random() < 0.8 else "", R.choice(ZONES))
    if R.random() < 0.15:
        s += R.choice([" (PDT)", " (comment)", "  ", " ()"])
    add("mdate", s)
    add("mdate", mutate(s.encode(), DATE_TOK))

HDR_KEYS = ["From", "To", "subject", "X-Lower", "content-type", "Bad Key", "x-ü", "Received", "", "a_b", "MIME-Version", "Date"]
HDR_TOK = ["\r\n", "\n", "\r", " ", "\t", ":", "\r\n ", "\r\n\r\n", "\n\n", b"\xff", "\x00", "é", "..", ".\r\n", "\r\n.\r\n", "250-", "250 ", "550"]


def header_block(eol):
    lines = []
    for _ in range(R.randint(0, 5)):
        k = R.choice(HDR_KEYS)
        v = R.choice(["value", " spaced ", "a\tb", "=?utf-8?q?x?=", "", "ü", "x" * R.randint(1, 30)])
        line = "%s:%s%s" % (k, R.choice(["", " ", "  "]), v)
        if R.random() < 0.2:
            line += eol + R.choice([" ", "\t"]) + "continued"
        lines.append(line)
    return eol.join(lines) + eol


for _ in range(N):
    eol = R.choice(["\r\n", "\n"])
    msg = header_block(eol) + (eol if R.random() < 0.85 else "") + R.choice(["", "body", "line1" + eol + "line2" + eol])
    add("mmsg", msg)
    add("mmsg", mutate(msg.encode(), HDR_TOK))

# ---- textproto ----

for _ in range(N):
    eol = R.choice(["\r\n", "\n"])
    form = R.randrange(3)
    if form == 0:
        t = header_block(eol) + eol + "rest"
    elif form == 1:
        code = R.choice(["220", "250", "550", "421", "2500", "25", "abc", "099"])
        n = R.randint(0, 3)
        t = "".join("%s-line %d%s" % (code, i, eol) for i in range(n)) + "%s %s%s" % (code, R.choice(["ok", "done", ""]), eol)
        if R.random() < 0.2:
            t = t.replace(code + "-line 1", R.choice(["  continued", "251-other"]))
    else:
        body = [R.choice(["line", ".dot", "..two", ".", "", " sp", "x" * 20]) for _ in range(R.randint(0, 4))]
        t = eol.join(body) + eol + "." + eol + R.choice(["", "after"])
    add("tp", t)
    add("tp", mutate(t.encode(), HDR_TOK))
for _ in range(N // 4):
    add("tp", "".join(R.choice(["content-type", "X-ü", "a b", "-", "--x", "foo-BAR", "\t x ", "Ünicode", "_", "a1-2b"]) for _ in range(R.randint(1, 3))))

# ---- mime ----

TYPES = ["text/html", "TEXT/Plain", "multipart/form-data", "application/x-www-form-urlencoded", "image/svg+xml", "form-data", "attachment", "text/", "/html", "text//x", "a/b/c", "x-weird;"]
PARAMS = ["charset=utf-8", 'charset="UTF-8"', "boundary=----abc", 'name="a b"', 'name="a\\"b"', "filename*=utf-8''na%C3%AFve.txt",
          "filename*=iso-8859-1''caf%E9", "filename*=us-ascii''%FF", "title*0=abc", "title*1=def", "title*0*=utf-8''%C3%A9", "title*1*=%C3%A9",
          "a=1", "A=2", "x=", "=y", "q", "empty=\"\"", "dup=1", "dup=1", "dup=2", "k=v;", "big=\"" + "x" * 80 + "\"", "ü=1", "k=ü", "k=\"ü\""]
MT_TOK = [";", "=", '"', "\\", "*", "'", "%", " ", "\t", "/", "é", "%C3", "*0", "*1*", "\x00"]
for _ in range(N):
    s = R.choice(TYPES) + "".join(R.choice(["; ", ";", " ; "]) + R.choice(PARAMS) for _ in range(R.randint(0, 4)))
    add("mtype", s)
    add("mtype", mutate(s.encode(), MT_TOK))

WORDS = ["=?utf-8?q?caf=C3=A9?=", "=?UTF-8?Q?a_b?=", "=?utf-8?b?w6k=?=", "=?iso-8859-1?q?caf=E9?=", "=?ISO-8859-1?B?6Q==?=", "=?us-ascii?q?=FF?=",
         "=?koi8-r?q?x?=", "=?utf-8?x?bad?=", "=?utf-8?q??=", "=??q?x?=", "=?utf-8?q?=ZZ?=", "=?utf-8?b?!!?=", "plain", "=?utf-8*en?q?x?=",
         "=?utf-8?q?a?= =?utf-8?q?b?=", "=?utf-8?q?a?=\r\n =?utf-8?q?b?=", "x=?utf-8?q?y?=z", "=?utf-8?q?=C3?=", "=?utf-8?q?=A9?="]
W_TOK = ["=?", "?=", "?", "=", "_", " ", "q", "b", "utf-8", "=C3", "=A9", "\t", "é"]
for _ in range(N):
    s = " ".join(R.choice(WORDS) for _ in range(R.randint(1, 3)))
    add("mword", s)
    add("mword", mutate(s.encode(), W_TOK))
for _ in range(N // 4):
    add("mword", "".join(R.choice(["a", " ", "é", "日本語", "=", "?", "_", "\t", "x" * 30, "ÿ", "\U0001f600", "\x7f", "\x01"]) for _ in range(R.randint(1, 12))))

QP_TOK = ["=", "=\r\n", "=\n", "=3D", "=3d", "=ZZ", " \r\n", "\t\n", "\r", "\n", b"\x00", b"\x80", b"\xff", "=0", "= \n", "x" * 80]
for _ in range(N):
    lines = []
    for _ in range(R.randint(0, 4)):
        lines.append("".join(R.choice(["abc", " ", "\t", "=3D", "=C3=A9", "=\r\n", "=\n", "x" * R.randint(1, 90), "é", "= ", "=4", "tail "]) for _ in range(R.randint(0, 6))))
    t = R.choice(["\r\n", "\n"]).join(lines)
    add("qp", t)
    add("qp", mutate(t.encode(), QP_TOK))
SNIFF = [b"<!DOCTYPE HTML>", b"<html>", b"  <script", b"<?xml", b"%PDF-", b"\x89PNG\r\n\x1a\n", b"GIF89a", b"\xff\xd8\xff", b"PK\x03\x04", b"\x1f\x8b\x08",
         b"RIFF\x00\x00\x00\x00WEBPVP", b"OggS\x00", b"\x00\x00\x01\x00", b"ID3", b"\xef\xbb\xbf", b"\xfe\xff", b"%!PS-Adobe-", b"\x00asm", b"wOFF", b"<!--", b"<p", b"<br "]
for _ in range(N // 2):
    t = R.choice(SNIFF) + rbytes(R.randint(0, 12)) if R.random() < 0.7 else R.choice([b"\t\n ", b""]) + R.choice(SNIFF) + R.choice([b" ", b">", b"x", b""])
    add("qp", t)

# ---- xml ----

XNAMES = ["a", "b", "item", "x:y", "p:q", "ns:item", "_u", "é", "a.b", "a-b", "xml", "XmlThing", "br", "p", "1bad", ":c", "d:"]
XTEXT = ["text", " ", "\n", "&amp;", "&lt;", "&gt;", "&quot;", "&apos;", "&#65;", "&#x1F600;", "&#0;", "&nbsp;", "&bogus;", "]]>", "\r\n", "\r", "é", "&", "<![CDATA[x<y]]>", "<![CDATA[]]>", "\t", "\u00a0"]
XATTR_VALS = ["v", "", "a&amp;b", "&lt;", "x\"y", "é", "&#10;", "\t", "u r l", "http://e.com/ns"]


def xml_attrs(depth):
    out = []
    for _ in range(R.randint(0, 3) if R.random() < 0.6 else 0):
        k = R.choice(["id", "name", "xmlns", "xmlns:p", "xmlns:x", "p:attr", "x:id", "lang", "xml:lang", "a"])
        v = R.choice(XATTR_VALS)
        out.append(' %s=%s' % (k, R.choice(['"%s"' % v.replace('"', "&quot;"), "'%s'" % v.replace("'", "&apos;")])))
    return "".join(out)


def xml_el(depth):
    n = R.choice(XNAMES)
    if depth > 4 or R.random() < 0.15:
        return "<%s%s/>" % (n, xml_attrs(depth))
    kids = []
    for _ in range(R.randint(0, 4)):
        r = R.random()
        if r < 0.4:
            kids.append(xml_el(depth + 1))
        elif r < 0.8:
            kids.append(R.choice(XTEXT))
        elif r < 0.88:
            kids.append("<!--%s-->" % R.choice(["c", " note ", "-", "a--b", ""]))
        elif r < 0.95:
            kids.append("<?%s %s?>" % (R.choice(["pi", "xml-stylesheet", "xml", "x"]), R.choice(["", "a=1", "?", "href='x'"])))
        else:
            kids.append("<!%s>" % R.choice(["DOCTYPE x", "ENTITY e 'v'", "[CDATA[", "-- c --"]))
    return "<%s%s>%s</%s>" % (n, xml_attrs(depth), "".join(kids), n)


XML_TOK = ["<", ">", "/", "</a>", "<a>", "&", ";", '"', "'", "=", "<!--", "-->", "<?", "?>", "<![CDATA[", "]]>", " ", "\n", "é", "\x00", "&#", "xmlns:p=\"u\" ", ":", "<!DOCTYPE d [<!ENTITY e 'x'>]>"]
for _ in range(N):
    doc = ""
    if R.random() < 0.3:
        doc += R.choice(['<?xml version="1.0"?>', '<?xml version="1.0" encoding="UTF-8"?>\n', '<?xml version="1.1"?>', '<?xml version="1.0" encoding="latin1"?>', "<!DOCTYPE html>\n"])
    doc += R.choice(["", "\n", " ", "<!-- pre -->"]) + xml_el(0) + R.choice(["", "\n", " ", "<!-- post -->", "<?pi x?>", "text", "<b/>"])
    if R.random() < 0.2:
        doc = doc.replace("<a", '<a xmlns="urn:a" xmlns:p="urn:p"', 1)
    add("xml", doc)
    add("xml", mutate(doc.encode(), XML_TOK))


def xml_doc():
    def num():
        return R.choice(["1", " 42 ", "-7", "0x10", "1e3", "9223372036854775807", "9223372036854775808", "-9223372036854775809", "abc", "", " \n3\n ", "+5", "1_000", "٣"])

    def flt():
        return R.choice(["1.5", " 2 ", "-0", "1e308", "1e309", "NaN", "inf", "-Inf", "0x1p-2", "1_0.5", ".5", "abc", "", "4.9e-324", "1e-400"])

    def boolean():
        return R.choice(["true", "false", "1", "0", " true ", "TRUE", "t", "yes", "", "F"])

    def txt():
        return R.choice(["hello", "a &amp; b", "<![CDATA[<raw>]]>", "", " sp ", "é", "&#x9;tab", "line\nbreak", "]]&gt;"])

    parts = []
    fields = [
        lambda: "<title>%s</title>" % txt(),
        lambda: "<count>%s</count>" % num(),
        lambda: "<ratio>%s</ratio>" % flt(),
        lambda: "<ok>%s</ok>" % boolean(),
        lambda: "<note>%s</note>" % txt(),
        lambda: "<opt>%s</opt>" % num(),
        lambda: "<items>%s</items>" % "".join('<item id="%s"><name>%s</name><price>%s</price><tags>%s</tags></item>' % (num().strip() if R.random() < 0.8 else num(), txt(), flt(), "".join("<tag>%s</tag>" % txt() for _ in range(R.randint(0, 2)))) for _ in range(R.randint(0, 3))),
        lambda: "<n>%s</n>" % num(),
        lambda: '<inner id="%s"><name>%s</name></inner>' % (num(), txt()),
        lambda: "<a><b><c>%s</c></b></a>" % txt(),
        lambda: "<unknown>%s</unknown>" % txt(),
        lambda: txt(),
        lambda: "<!-- c -->",
        lambda: "<skip>s</skip>",
    ]
    for _ in range(R.randint(0, 10)):
        parts.append(R.choice(fields)())
    attrs = ""
    if R.random() < 0.8:
        attrs += ' version="%s"' % R.choice(["1", "2.0", "", "&amp;"])
    if R.random() < 0.4:
        attrs += ' lang="%s"' % R.choice(["en", ""])
    name = R.choice(["Doc", "Doc", "doc", "other", "p:Doc"])
    return '<%s%s>%s</%s>' % (name, attrs, "".join(parts), name)


for _ in range(N):
    d = xml_doc()
    add("xml", d)
    add("xml", mutate(d.encode(), XML_TOK + ["<count>1</count>", "<items><item id=\"x\"/></items>", "<n>5</n>"]))

# ---- toml ----

TKEYS = ["a", "b", "key", "bare-key", "bare_key", "1234", '"quoted"', '"a.b"', "'lit'", '""', "a.b", "x.y.z", '"é"', "é", "a . b", "true", "inf"]


def tval(depth=0):
    r = R.randrange(14 if depth < 2 else 11)
    if r == 0:
        return R.choice(['"s"', '"esc \\t \\n \\" \\\\"', '"\\u00e9 \\U0001F600"', '"\\e \\x41"', '"bad \\q"', "'lit \\ raw'", '""', '"é"', '"\\ud800"'])
    if r == 1:
        return R.choice(['"""\nmulti\nline"""', '"""a \\\n   b"""', "'''raw\n'''", '"""quote""\""""', '"""""""""'])
    if r == 2:
        return R.choice(["0", "42", "+17", "-5", "1_000", "0xDEAD_beef", "0o755", "0b1101", "9223372036854775807", "-9223372036854775808", "9223372036854775808", "012", "1__0", "_1", "0x", "+0", "-0"])
    if r == 3:
        return R.choice(["1.0", "3.1415", "-0.01", "5e+22", "1e06", "-2E-2", "6.626e-34", "224_617.445_991", "inf", "-inf", "nan", "+nan", "1e400", "1.", ".5", "0.1e", "1e_1", "-0.0", "1.7976931348623157e308", "5e-324"])
    if r == 4:
        return R.choice(["true", "false", "True"])
    if r == 5:
        return R.choice(["1979-05-27T07:32:00Z", "1979-05-27T00:32:00-07:00", "1979-05-27T00:32:00.999999-07:00", "1979-05-27 07:32:00Z", "1979-05-27t07:32:00z",
                         "1979-05-27T07:32:00", "1979-05-27T00:32:00.999999", "1979-05-27", "07:32:00", "00:32:00.999999", "07:32", "1979-05-27T07:32Z",
                         "2024-02-29", "2023-02-29", "1979-13-01", "1979-05-27T24:00:00", "1979-05-27T07:32:60Z", "1979-05-27T07:32:00+24:00", "1979-05-27T07:32:00.123456789123Z", "0000-01-01T00:00:00Z"])
    if r in (6, 7, 8, 9, 10):
        return R.choice(['"v"', "1", "2.5", "true", "1979-05-27"])
    if r == 11:
        items = [tval(depth + 1) for _ in range(R.randint(0, 4))]
        sep = R.choice([", ", ",", ",\n  ", " , "])
        return "[" + R.choice(["", "\n", " "]) + sep.join(items) + R.choice(["", ",", ", # c\n", "\n"]) + "]"
    items = ["%s = %s" % (R.choice(TKEYS), tval(depth + 1)) for _ in range(R.randint(0, 3))]
    return "{" + R.choice([" ", "", "\n"]) + R.choice([", ", ",\n"]).join(items) + R.choice([" ", "", ",", "\n"]) + "}"


def toml_doc():
    lines = []
    for _ in range(R.randint(0, 4)):
        lines.append("%s = %s%s" % (R.choice(TKEYS), tval(), R.choice(["", " # comment", "  "])))
    for _ in range(R.randint(0, 3)):
        h = R.choice(TKEYS + ["a.b.c", "tbl", "tbl.sub", '"q t"'])
        lines.append(R.choice(["[%s]", "[[%s]]", "[ %s ]", "[[ %s ]]"]) % h)
        for _ in range(R.randint(0, 3)):
            lines.append("%s = %s" % (R.choice(TKEYS), tval()))
    if R.random() < 0.1:
        lines.insert(0, R.choice(["# top comment", "", "\ufeffa = 1"]))
    return R.choice(["\n", "\r\n"]).join(lines) + R.choice(["", "\n"])


def conf_doc():
    ws = ["title = %s" % R.choice(['"T"', "'lit'", "1", '"é"']),
          "n = %s" % R.choice(["1", "-2", "0x10", "1.5", '"3"', "9223372036854775807", "true"]),
          "on = %s" % R.choice(["true", "false", "1"]),
          "list = %s" % R.choice(["[1, 2, 3]", "[]", "[1, \"x\"]", "[[1]]", "1"]),
          "names = %s" % R.choice(['["a", "b"]', "[]", "['x', \"y\"]", "[1]"]),
          "opt = %s" % R.choice(['"o"', "1", "''"]),
          "nested = %s" % R.choice(["[[1, 2], [3]]", "[[], []]", "[]", "[1]"]),
          '"quoted key" = %s' % R.choice(['"q"', "'x y'"]),
          "unknown = 1",
          "labels.a = %s" % R.choice(['"x"', "1"]),
          "owner.host = 'h'",
          "owner = { host = %s, port = %s, tags = [%s] }" % (R.choice(['"h"', "'h2'"]), R.choice(["80", "-1", '"p"']), R.choice(['"t"', "", '"a", "b"'])),
          ]
    lines = R.sample(ws, R.randint(0, len(ws)))
    for _ in range(R.randint(0, 3)):
        sect = R.choice(["[owner]", "[[servers]]", "[[servers]]", "[labels]", "[extra]", "[owner.deep]", "[servers]"])
        lines.append(sect)
        for _ in range(R.randint(0, 3)):
            lines.append(R.choice(["host = %s" % R.choice(['"s1"', "'s2'", '"ü"']), "port = %d" % R.randint(0, 70000), "tags = ['x', 'y']", "on = true", "k = 'v'", "z = 1", "x.y = 2"]))
    return "\n".join(lines) + "\n"


TOML_TOK = ["=", "[", "]", "[[", "]]", "{", "}", ",", ".", '"', "'", '"""', "#", "\n", "\r\n", " ", "\t", "\\", "_", "e", "\x00", "é", "a = 1\n", "[a]\n"]
for _ in range(N):
    d = toml_doc()
    add("toml", d)
    add("toml", mutate(d.encode(), TOML_TOK))
for _ in range(N // 2):
    d = conf_doc()
    add("toml", d)
    add("toml", mutate(d.encode(), TOML_TOK))

# ---- cbor ----

import struct


def chead(major, n, form=None):
    """the head of major type `major` with argument n; form forces a size
    (0: in the byte, 1, 2, 4, 8 bytes), else the preferred one"""
    if form is None:
        form = 0 if n < 24 else 1 if n < 256 else 2 if n < 65536 else 4 if n < 2 ** 32 else 8
    if form == 0:
        return bytes([major << 5 | n])
    ai = {1: 24, 2: 25, 4: 26, 8: 27}[form]
    return bytes([major << 5 | ai]) + n.to_bytes(form, "big")


def cint():
    n = R.choice([0, 1, 23, 24, 255, 256, 65535, 65536, 2 ** 32 - 1, 2 ** 32, 2 ** 63 - 1, 2 ** 63, 2 ** 64 - 1, R.randrange(1000), R.randrange(2 ** 64)])
    form = None
    if R.random() < 0.15:
        # not the preferred serialization
        form = R.choice([f for f in (1, 2, 4, 8) if n < 256 ** f] or [None])
    return chead(R.choice([0, 1]), n, form)


def cfloat():
    v = R.choice([0.0, -0.0, 1.0, 1.5, -2.5, 65504.0, 1e300, 5e-324, 1.1, 0.1, float("inf"), float("-inf"), float("nan"), 3.4028234663852886e38, 1e-7, 100000.0, 2.0 ** -24])
    k = R.randrange(3)
    try:
        if k == 0:
            return b"\xf9" + struct.pack(">e", v)
        if k == 1:
            return b"\xfa" + struct.pack(">f", v)
    except (OverflowError, struct.error):
        pass
    if R.random() < 0.1:
        return R.choice([b"\xf9\x7e\x01", b"\xfa\x7f\xc0\x00\x01", b"\xfb\x7f\xf8\x00\x00\x00\x00\x00\x01", b"\xf9\xfc\x00", b"\xf9\x00\x01"])
    return b"\xfb" + struct.pack(">d", v)


CTEXT = ["", "a", "IETF", "\"\\", "\u00fc", "\u6c34", "\U00010151", "\x00", "\x7f", "é" * 30]


def citem(depth=0):
    r = R.randrange(13 if depth < 4 else 6)
    if r == 0:
        return cint()
    if r == 1:
        b = rbytes(R.choice([0, 1, 4, 30]))
        return chead(2, len(b)) + b
    if r == 2:
        t = R.choice(CTEXT).encode()
        if R.random() < 0.05:
            t = R.choice([b"\xff", b"\xc3", b"\xed\xa0\x80", b"a\x80"])
        return chead(3, len(t)) + t
    if r == 3:
        return cfloat()
    if r == 4:
        return R.choice([b"\xf4", b"\xf5", b"\xf6", b"\xf7", b"\xf0", b"\xf8\x20", b"\xf8\xff", b"\xf8\x18", b"\xf8\x00", b"\xe0", b"\xf3"])
    if r == 5:
        # indefinite strings
        major = R.choice([2, 3])
        chunks = b"".join(chead(major, 2) + (b"ab" if major == 3 else b"\x01\x02") for _ in range(R.randint(0, 2)))
        return bytes([major << 5 | 31]) + chunks + b"\xff"
    if r in (6, 7):
        n = R.randint(0, 3)
        items = b"".join(citem(depth + 1) for _ in range(n))
        return (bytes([0x9f]) + items + b"\xff") if R.random() < 0.2 else chead(4, n) + items
    if r in (8, 9):
        n = R.randint(0, 3)
        keys = [citem(depth + 1) if R.random() < 0.3 else chead(3, 1) + R.choice([b"a", b"b", b"c"]) for _ in range(n)]
        if n and R.random() < 0.2:
            keys[-1] = keys[0]
        items = b"".join(k + citem(depth + 1) for k in keys)
        return (bytes([0xbf]) + items + b"\xff") if R.random() < 0.2 else chead(5, n) + items
    if r == 10:
        t = R.choice([0, 1, 2, 3, 4, 5, 21, 22, 23, 24, 32, 55799, 1000, 2 ** 64 - 1])
        if t == 0:
            c = R.choice([b"\x742013-03-21T20:04:00Z", b"\x781e2013-03-21T20:04:00.123456789+01:00", b"\x6a2013-03-21", b"\x01"])
        elif t == 1:
            c = R.choice([b"\x1a\x51\x4b\x67\xb0", b"\xfb\x41\xd4\x52\xd9\xec\x20\x00\x00", b"\x3a\x00\x01\x00\x00", b"\x1b\x7f\xff\xff\xff\xff\xff\xff\xff", b"\xf9\x7c\x00", b"\x61a"])
        elif t in (2, 3):
            mag = rbytes(R.choice([0, 1, 8, 9, 16]))
            c = chead(2, len(mag)) + mag if R.random() < 0.9 else cint()
        else:
            c = citem(depth + 1)
        return chead(6, t) + c
    if r == 11:
        return bytes([0xd9, 0xd9, 0xf7]) + citem(depth + 1)
    return chead(6, 1) + citem(depth + 1)


CBOR_TOK = [b"\xff", b"\x9f", b"\xbf", b"\x5f", b"\x7f", b"\x1c", b"\x1f", b"\xf8\x10", b"\xc2", b"\xc0", b"\x18", b"\x19\x01", b"\x80", b"\xa1", b"\x61", b"\xfb"]
for _ in range(2 * N):
    d = citem()
    add("cbor", d)
    add("cbor", mutate(d, CBOR_TOK))
# nesting: arrays and tags around the 128 default, maps, indefinite
for depth in (127, 128, 129, 200):
    add("cbor", b"\x81" * depth + b"\x01")
    add("cbor", b"\x9f" * depth + b"\x01" + b"\xff" * depth)
    add("cbor", b"\xc1" * depth + b"\x01")
    add("cbor", b"\xa1\x01" * depth + b"\x01")
# big arrays declared, few bytes (no allocation from a length)
for h in (b"\x9b\x7f\xff\xff\xff\xff\xff\xff\xff", b"\x5b\xff\xff\xff\xff\xff\xff\xff\xff", b"\xbb\x00\x00\x00\x01\x00\x00\x00\x00", b"\x9a\x00\x00\x00\x11"):
    add("cbor", h + b"\x01" * 17)

# ---- multipart ----

MP_TOK = ["--", "\r\n", "\n", "\r\n\r\n", ":", " ", "=", "=\r\n", "=3D", "\"", ";", "--b--", "\r\n--b\r\n", b"\xff", "é", "\x00"]
for _ in range(N):
    b = R.choice(["b", "boundary", "----WebKitFormBoundary7MA4YWxkTrZu0gW", "a b", "x" * 70, "é", "=?", "b--"])
    eol = R.choice(["\r\n", "\r\n", "\n"])
    parts = []
    for _ in range(R.randint(0, 4)):
        hs = []
        name = R.choice(["f", "file", "a b", "é", "", 'q\\"x'])
        if R.random() < 0.85:
            cd = "form-data; name=\"%s\"" % name
            if R.random() < 0.4:
                cd += "; filename=\"%s\"" % R.choice(["a.txt", "../../etc/passwd", "C:\\x\\y.png", "", "é.bin", "dir/sub/f"])
            if R.random() < 0.1:
                cd = R.choice(["attachment; filename=x", "form-data", "form-data; name*=utf-8''%C3%A9", "form-data; name=unquoted"])
            hs.append("Content-Disposition: " + cd)
        if R.random() < 0.3:
            hs.append("Content-Type: " + R.choice(["text/plain", "application/octet-stream", "image/png; x=1"]))
        if R.random() < 0.2:
            hs.append("Content-Transfer-Encoding: " + R.choice(["quoted-printable", "QUOTED-PRINTABLE", "base64", "8bit"]))
        if R.random() < 0.1:
            hs.append(R.choice(["X-A: 1", "X-A: 2", "x-lower: v", " folded", "Bad Header", "Empty:"]))
        data = R.choice(["", "value", "line1" + eol + "line2", "caf=C3=A9 =3D x=\r\n y", "--" + b, "x" * 100, "\x00\x01", "é"])
        parts.append("--" + b + R.choice([eol, " " + eol, "\t" + eol]) + eol.join(hs) + eol + eol + data)
    body = R.choice(["", "preamble" + eol]) + eol.join(parts) + (eol + "--" + b + "--" if R.random() < 0.85 else "") + R.choice(["", eol, "epilogue"])
    data = b.encode() + b"\x00" + body.encode()
    add("mp", data)
    add("mp", mutate(data, MP_TOK))

with open(out_path, "w") as f:
    for c in cases:
        f.write(c + "\n")
