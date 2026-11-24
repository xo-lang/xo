# 0765: xo api-diff, a module's surface and body change since a revision

Status: Accepted (owner 2026-11-23, xw ask #347, decision #357; xw-1,
task #818). Built 2026-11-23 (compiler/xo/apidiff.xo, apidiff_test.xo);
the consumers in 4 are their own tasks. Asked for by the owner on 2026-11-23 (agent survey item 5).

## Context

Two checks need to know whether a module's code changed in a way that
matters, and both now guess from line diffs:

- Std evidence currency (decision 0760 as amended, xw ask #335):
  `scripts/stdcov -release` calls a module's evidence current while none
  of its own code changed since the evidence commit. release_own.go
  counts `git diff -w -U0` lines that are not blank or `//` comments. A
  `///` doc edit, a moved declaration, a reflowed signature or a
  renamed local all count as code. Classifying #789 to #791 took hand
  stripping of such diffs.
- The std/changes rule (decision 0276) wants an entry for a user
  visible change. Nothing tells an agent whether a diff touched the
  public surface (needs an entry, maybe a CHANGELOG Breaking line) or
  only bodies (a fix or perf entry) or neither (docs, formatting).

The compiler already has the pieces: `parser.parse_file` gives each
top level declaration with its span, `pub` marks what is exported (spec/core.md:
"Exported names are marked with `pub`, not by capitalization"), and
compiler/xo/since.xo (decision 0701) already hashes declarations at a git
revision against the work tree for `xo test --since`.

## Decision

1. `xo api-diff MODULE REV [REV2]` compares MODULE at the git revision
   REV with REV2 (default: the work tree). MODULE is a std module
   (`std/json`, its own files as `xo test --std-module` and stdcov
   count them: MODULE.xo, its directory, native/MODULE.xo and
   native/MODULE_native.xo, never `_test.xo` or testdata) or a module
   directory with an xo.mod (every `.xo` file below it but tests).
2. Each top level declaration is keyed by kind and name (a method by
   its receiver type too). For each key on either side it reports:
   - surface: the declaration is `pub` on either side and its
     signature differs: added, removed, `pub` gained or lost, a
     changed function signature (parameters, result, `uses`, generic
     bounds), a struct's `pub` fields, an enum's variants (an added
     variant of a `pub open enum` is marked additive, decision 0567),
     an interface's methods, a type alias target, a `pub const`'s type
     or value;
   - behavioral: the signature is the same but the token stream of
     the body differs;
   - nothing: the token streams are equal.
   Token streams come from compiler/lexer with comments (`//`, `///`,
   `/* */`) and whitespace dropped, so docs, formatting and moving a
   declaration within or between the module's files are no change. A
   private declaration is only ever behavioral (its change reaches the
   surface only through `pub` code, which is then reported itself).
3. Output: one line per changed declaration, `surface KIND NAME: WHAT`
   or `body KIND NAME`, sorted by file and name; `--json` gives
   `{module, rev, rev2, surface: [...], body: [...]}` with each entry's
   old and new signature text. Exit 0: no change; 1: behavioral only;
   2: a surface change; 3: a usage or git error (a revision or module
   that does not exist), the error on stderr.
4. Consumers, each in its own task after this is built:
   - stdcov's own code bar uses `xo api-diff std/M EVIDENCE_COMMIT HEAD`
     exit 0 for "unchanged" in place of codeLines, so a doc edit no
     longer makes evidence stale;
   - TestStdChecks (or pushq's std check) asks for a std/changes entry
     when api-diff of a pushed std module exits 1 or 2 against the
     merge base, and a CHANGELOG line when it exits 2 with a removal
     or a changed signature.
     Built (task #830, 2026-11-23) as pushq.sh's content rule
     gate_std_unlogged (scripts/lead/gatelib.sh): each std module whose
     own files change (std/M.xo, std/M/, std/native/M.xo and
     M_native.xo; not tests or testdata) needs an added std/changes/M.md
     line when api-diff against origin/main exits 1 or 2, a new module
     its std/changes file, and a `removed`, `no longer pub` or
     `signature changed` surface line an added CHANGELOG.md line. An
     internal change passes with `PUSHQ_STDLOG_OK='<the reason>'`, which
     the push log keeps. Over main's last 300 commits it names 13, every
     one a std/native record and replay part (decision 0350) that logged
     only in CHANGELOG.md; none lacked a CHANGELOG line.
5. Proof before it replaces codeLines: rerun the #789 to #791
   classification (82 modules with real changes since their evidence on
   06c3521b21) with api-diff and list each module where the two
   disagree, with the reason, in the task's note.
   Result (task #828, 2026-11-23): of the 309 (module, evidence commit)
   rows, api-diff exits 0 on 72, 1 on 111 and 2 on 126, with no false
   alarm (every exit 1 or 2 row changes the module's own files). Every
   exit 0 row changes only std/native/llrt files, which codeLines
   charges to every module whose closure holds them and api-diff reads
   for none. 7 modules disagree: tls, udp and pty (their own llrt code,
   so api-diff misses it) and gif, mail, otp and otlp (llrt code of a
   used module, so codeLines charges them for it). Step 4a waits on an
   owner for each llrt file that both tools read.
4a. Owner header (lead, task #829, 2026-11-23): every non-test
   std/native/llrt file, and every std/native file that is no module's
   own file (rt.xo, rttest.xo, rthttp.xo, sys_*.xo), starts with
   `// owner: M`: the std module whose code it is, or `rt` for runtime
   the prelude reaches or that no single module owns. The owners were set
   from the `use native/llrt/X` graph: a file the prelude reaches is rt; a
   file one module reaches is that module's; a file several reach is the
   lowest of them (the one in every other's closure; std/internal only
   when nothing else reaches it), else rt; by hand, tzhost and tzrules
   are time's and flate is compress's (217 files with the std/native
   ones: 146 rt, 17 tls, 15 http, 10 crypto, 7 internal, 6 sql, 6 time,
   4 x509, the rest 1 or 2 each). api-diff reads the files
   owned by M as M's implementation (`git grep` of the header at the
   revision); stdcov's ownerOf charges a file owned by another module to
   that module (a used module, not own code), and an rt file stays the
   own code of every module whose closure holds it. repotest
   TestLLRTOwners fails a file with no header or an owner that is not rt
   or a std module, so a new file cannot be silently unowned. The
   generators of digest_tables, hpack tables, http1 tables, num tables
   and unicode_tables write the header.
   With the headers in, stdcov's own code bar (release_own.go
   ownChanged) asks `xo api-diff std/M EVIDENCE_COMMIT HEAD` about M's own
   files (std/M.xo, its std/native files, the llrt files it owns): exit 0
   is unchanged, so a doc edit, a reformat or a moved declaration no
   longer makes evidence stale; exit 1 or 2 is changed. The closure's
   shared files (`// owner: rt`, std/M/ helpers) still go through
   changedSince's comment-blind compare, and an api-diff that cannot tell
   (exit 3, no xo) falls back to it for every file. codeLines stays as
   the line count in the reason text.

Built with one addition (2026-11-23): std's export rule (the checker's
exports_all). A std module std/merged.txt does not list (decision 0588)
exports every item of its own files, `pub` or not, so each counts as
`pub` here; declarations in its std/native files (decision 0074) are
implementation, never surface, and keyed apart from the interface
declaration of the same name. Without the rule every std/json change
read as body only. A function's surface is its tokens before the body,
contracts included; a struct's is its tokens without its private fields
(a pub struct's private field is a body change); an enum, interface,
type and const are surface as a whole.

## Consequences

- Evidence goes stale only on token changes to a module's own code, so
  comment and doc work stops forcing evidence reruns.
- A renamed private helper with the same body still counts as a body
  change (two keys change). A rename map is out of scope; the result
  errs toward "changed", which is the safe side for both consumers.
- Token equality is not semantic equality: a change in a used std
  module or in the compiler can change behavior with no token change.
  0760's closure rule (every used module itself Proven) still covers the
  first; compiler changes stay outside what evidence currency checks.
- Signature comparison needs parsed types, not text, so two spellings
  of one signature (a reflowed parameter list) compare equal; the parser
  gives them, no checker run is needed, and api-diff stays fast (two
  parses of one module).

## Alternatives

- Keep line diffs and widen the strip list (`///`, block comments):
  still counts moves and reflows, and cannot tell surface from body.
- Hash each declaration's text (since.xo's DeclSum): counts doc and
  whitespace edits as changes; api-diff reuses its git and parse
  plumbing but compares tokens.
- Compare `xo doc` output for the surface: doc text changes would look
  like surface changes, and bodies are not covered.
- A checker based diff (resolved types, so an alias rename is seen as
  equal): slower and needs both revisions to type check; parsed
  signatures are enough for the two consumers.

Step 4a follow up (task #840, lead decision xw #369 on #837, 2026-11-24):
the crypto and x509 llrt files were `// owner: rt` because the prelude
reached them (prelude, userfs.xo, keychain.xo, tlscert.xo, x509cert.xo),
only for keychain's dlopen of the Security framework (tlscert.fw). That
lookup moved to std/native/llrt/secfw.xo (owner rt), so the prelude no
longer reaches them, and 17 files took the lowest module that reaches
them: crypto (asn1, digest, digest_tables, ed25519, nistec, nistec_g256,
nistec_gtab, rsa, sha1, sha256, x25519, x25519_btab) and x509 (cbyte,
http1_tables, neturl, tlscert, x509cert). A change to them now resets
crypto's or x509's evidence and the modules that use those, not every
module's. repotest TestPreludeReachesOnlyRT keeps every llrt file the
prelude reaches owned by rt.
