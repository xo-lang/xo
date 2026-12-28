package xotool

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The classes of a setting the driver or the code generation reads
// (decision 0275, "Audit of the inputs outside the closure"). keyed: a
// key header holds it (the token names where); bypass: the backend caches
// are not used when it is set (the token is in the bypass condition);
// content: it changes which functions or modules exist, and every entry
// is keyed by its function's or module's content; link: the cc and link
// steps, whose object and binary keys hold their flags and inputs (the
// binary cache keeps self_id); none: no effect on an entry's bytes
// (paths, jobs, reporting, cache and test switches).
type inputClass struct {
	class string
	token string
}

// codegenEnv classifies every environment variable compiler/xo and the
// code generation closure read. A new one fails TestCodegenInputsClassified
// until it is added here: if it can change generated code, it goes into a
// key header (or the bypass) first.
var codegenEnv = map[string]inputClass{
	"XO_ARM64_REGS":           {"keyed", "regs=${m.arm64_regs}"},
	"XO_ARM64_PAD":            {"keyed", "pad=${m.arm64_pad}"},
	"XO_ARM64_FN_ALIGN":       {"keyed", "fnalign=${m.arm64_fn_align}"},
	"XO_THREAD_SWITCH":        {"bypass", "passes_changed(os)"}, // decision 0397's per function filter, for bisecting
	"XO_POISON_FRAMES":        {"keyed", "poison=${m.poison_frames}"},
	"XO_FIELD_VIEW":           {"keyed", "fview=1"},
	"XO_HEAP_GUARD":           {"keyed", "guard=${m.heap_guard}"},
	"XO_NOLIBC":               {"keyed", "nolibc=${m.nolibc}"},
	"XO_INLINE_DENY":          {"keyed", "deny ${m.inline_deny"},
	"XO_PASSES":               {"bypass", "passes_changed(os)"}, // either a - or a + entry (main.xo passes_changed, from arm64.parse_passes)
	"XO_NATIVE_RACE":          {"bypass", "gm.race"},
	"XO_COVER":                {"bypass", `o.cover == "func"`}, // decision 0790: an instrumented function skips the function caches (cover_funcs clears its body id) and std's object
	"XO_COVERPROFILE":         {"none", ""},                    // where the program writes its coverage profile, read at run time
	"XO_MAP_LOG":              {"keyed", "maplog=${m.map_log}"},
	"XO_LOWER":                {"keyed", "lower=${c.lower_off"}, // the front end key (bcache.xo); the SSA bodies the backend keys hash differ too
	"XO_PREEMPT_POLLS":        {"keyed", "nopreempt=${m.no_preempt}"},
	"XO_ASYNC_PREEMPT":        {"keyed", "async=${m.async_preempt}"},
	"XO_INLINE_BREAK":         {"none", ""}, // breaks the inlined module on purpose; verify then fails the build
	"XO_DEBUG_VERIFY":         {"none", ""}, // 1 reruns decision 0554's frame list check before code generation and fails the build on an escape; the output is the same
	"XO_DCE":                  {"content", ""},
	"XO_LAZY_LANDINGS":        {"content", ""}, // decision 0562: landings made in rc_func; the bodies the caches key change, and cln_flags holds lazy=
	"XO_LLRT_C":               {"content", ""},
	"XO_CHECK_EAGER":          {"content", ""},
	"XO_STD_ROOTS":            {"content", ""}, // decision 0388 1b: every std function a root; the module's content says so
	"XO_STD_CONC":             {"content", ""}, // decision 0388: the unwinding checks fixed on or off; the SSA bodies every key hashes differ
	"XO_ITAB":                 {"content", ""}, // decision 0613 step 5 stage 1: interface values in option B's form; the SSA bodies every key hashes differ, and the front end cache is off
	"XO_STD_OBJ":              {"content", ""}, // decision 0388 stage 4: std's object (XO_STD_ROOTS, the program's functions left out, weak helpers: " weak=1" in the fn and part keys); written to a directory, not linked
	"XO_CHECK_NO_PARSE_CACHE": {"none", ""},
	"XO_LOOKUP_EAGER":         {"none", ""}, // xo refs and the agent server's lookups (cli/semantic, reached through compiler/wasm's --play repl): no code
	"XO_INTERNAL_MCP_READS":   {"none", ""}, // xo check and xo query write the files their check read there, for xo mcp's kept answers (cli/core, cli/semantic): no code
	"XO_REPL_HISTORY":         {"none", ""}, // xo repl's history file (cli/repl, reached through compiler/wasm's --play repl): no code
	"XO_REPL_WARM":            {"none", ""}, // xo repl's warm-up build (cli/repl): no code
	"XO_STD":                  {"content", ""},
	"XO_ZONEINFO":             {"content", ""},
	"XO_CBIND_DIR":            {"content", ""},
	"XO_GOBIND":               {"content", ""},
	"XO_GOBIND_DIR":           {"content", ""},
	"XO_GOBIND_LOCAL":         {"content", ""}, // which helper writes a binding (decision 0393), as XO_GOBIND
	"XO_PDB_OBJ":              {"none", ""},    // 0: the PDB from the image, not each object's cached part: the same bytes
	"XO_PDB_OBJ_CHECK":        {"none", ""},    // prints the per-object DWARF check, changes no output
	"XO_MODCACHE":             {"content", ""},
	"XO_OFFLINE":              {"none", ""},
	"XO_GIT_LOW_SPEED_TIME":   {"none", ""}, // a test knob (cmd/xo TestGitStalledRemote) for git's http.lowSpeedTime; no output changes
	"XO_SUMDB_REFRESH_MIN":    {"none", ""}, // a test knob (cmd/xo checksum log tests) for sumdb serve's --refresh minimum; no output changes
	"XO_WHOLE_BUILD":          {"none", ""}, // off: a build or run does not use the run cache (decision 0360), whose key holds every XO_ value
	"XO_WORK":                 {"content", ""},
	"XO_LLVM_OPT":             {"link", ""},
	"XO_LLVM_LTO":             {"link", ""},
	"XO_LLVM_SPLIT":           {"link", ""},
	"XO_LLVM_TEST_SPLIT":      {"link", ""},
	"XO_LLVM_JOBS":            {"none", ""},
	"XO_SYSROOT":              {"link", ""},
	"XO_FREEBSDSYSROOT":       {"link", ""},
	"XO_LINUXSYSROOT":         {"link", ""},
	"XO_RISCV64":              {"link", ""}, // decision 0779: -march in llvm_cross_flags, so in lk.flags (the binary key) and the split objects' keys
	"XO_WINSYSROOT":           {"link", ""},
	"XO_WIN_NOCRT":            {"link", ""},
	"XO_TSAN_RUNTIME":         {"link", ""},
	"XO_RACE_RUNTIME":         {"link", ""}, // the runtime's path, in macho_bin_key
	"XO_CC":                   {"link", ""},
	"XO_C_OWN_LD":             {"link", ""}, // task #1572: a linux `use c` program linked by Xo's ELF linker (its own binary key, macho_bin_key) and built separately
	"XO_CLANG":                {"link", ""},
	"XO_GO":                   {"link", ""},
	"XO_GOCACHE":              {"link", ""},
	"XO_GOTIMERS":             {"link", ""},
	"XO_GO_RT_LOCK":           {"none", ""},    // off: Go backend builds skip the per-runtime-variant lock on a cold Go cache (gobackend.xo cold_rt_lock); the same binary
	"XO_GO_PROTO":             {"content", ""}, // decision 0542: all keeps every protocol method; the generated Go's text says which
	"XO_ASM_FN_EMIT":          {"none", ""},    // off: xo asm --fn generates every function and filters the text (decision 0750); a build's code is the same
	"XO_EMIT_JOBS":            {"none", ""},    // the parts never depend on the task count
	"XO_EMIT_MEM":             {"none", ""},    // how many parts run at once (a memory bound, decision 0448 stage 3); the parts never depend on it, as XO_EMIT_JOBS
	"XO_TEXT_SPILL":           {"none", ""},    // where the parts' text waits between emit and assembly (memory or an unlinked file, decision 0629); the text is the same
	"XO_HOST_CORES":           {"none", ""},    // the cores probed once a process (split.xo host_counts): job counts only, as XO_EMIT_JOBS
	"XO_BACKEND_CACHE":        {"none", ""},
	"XO_BACKEND_CACHE_DIR":    {"none", ""},
	"XO_CACHE_HOME":           {"none", ""}, // where every cache of xo goes (decision 0772): the directory that stands for the user cache directory; the files written are the same
	"XO_BIN_CACHE":            {"none", ""},
	"XO_CHAIN_KEYS":           {"none", ""}, // the cleanup cache (decision 0382); every build writes the same binary
	"XO_CHK_CACHE":            {"none", ""},
	"XO_STD_EXPORT":           {"none", ""},
	"XO_STD_DECL_PARSE":       {"none", ""},                                    // decision 0428: std declarations parsed alone or by module; the same trees
	"XO_STD_TREES_TEST":       {"none", ""},                                    // stage 2's rebuild test: every std tree pending, the front end built again (same output)                                    // std's declarations from records (decision 0388); the same tables
	"XO_STD_FACTS_DUMP":       {"none", ""},                                    // writes std's facts to a file (decision 0388); the build is the same
	"XO_STD_FACTS_VERIFY":     {"none", ""},                                    // compares a std facts file with the build's own (decision 0388); the build is the same
	"XO_STD_STORE":            {"none", ""},                                    // links through std's indexed store (decision 0388 stage 4); the parts' binary, byte for byte
	"XO_SEPCOMP_STORE":        {"none", ""},                                    // links a separately compiled program through std's store (decision 0388); the same binary as through std's objects
	"XO_STD_STORE_CHECK":      {"none", ""},                                    // also links the parts and fails on a difference
	"XO_STD_STORE_REPEAT":     {"none", ""},                                    // times N more store links (a measurement)
	"XO_DATA_SHIFT":           {"link", ""},                                    // link_env_key holds it (the binary keys and std's half keys; TestLinkEnvKeyed), and std's compiled code does not change, so separate compilation stays on: decision 0459: zeros before .data's first input section, a layout sensitivity check
	"XO_BRANCH_REACH":         {"link", ""},                                    // link_env_key holds it (the binary keys and std's half keys; TestLinkEnvKeyed), and std's compiled code does not change, so separate compilation stays on: a small reach for the linkers' branch islands: veneers in a small program (a test of what code keeps in x16 and x17 across a call)
	"XO_STD_HALF":             {"link", ""},                                    // link_env_key holds it (the binary keys and std's half keys; TestLinkEnvKeyed), and std's compiled code does not change, so separate compilation stays on: off: a store link keeps the program in std's sections and reuses no std half (decision 0409); the layout, not the behavior, changes
	"XO_PREP_CACHE":           {"none", ""},                                    // off: a store link decides its kept atoms afresh (macho prepcache.xo); a hit links the same bytes
	"XO_SEPCOMP_BG":           {"none", ""},                                    // 0: a miss of std's variant starts no background build (decision 0388); the build is whole program either way
	"XO_STD_BG_CHILD":         {"none", ""},                                    // the background build of std's variant (stdcache.xo std_variant_peek's child): it takes the lock; the same entries
	"XO_STD_BG_WARM":          {"none", ""},                                    // 0: the background child does not build the program again after std's variants (stdcache.xo); the same entries
	"XO_STD_BG_WARM_OUT":      {"none", ""},                                    // the background child's warm build (main.xo): its output path; the same build, its output thrown away
	"XO_SEPCOMP":              {"keyed", "sepcomp ${crypto.sha256(b.freeze()"}, // std's functions as externs (decision 0388 stage 3): cache_id holds the facts' hash
	"XO_SEPCOMP_FACTS":        {"keyed", "sepcomp ${crypto.sha256(b.freeze()"},
	"XO_SEP_BUILD":            {"keyed", "sep=${c.sep_depth}:${c.sep_fns"}, // std functions built from source (task #712, decision 0757): cache_id holds the names and depth
	"XO_SEP_DEPTH":            {"keyed", "sep=${c.sep_depth}:${c.sep_fns"},
	"XO_SEP_INLINE":           {"keyed", "sepinl=1"},                           // 1: std functions std's facts mark small are built from source (decision 0762 stage 1)
	"XO_SEP_PGO":              {"keyed", "sep=${c.sep_depth}:${c.sep_fns"},     // 1: the layout's hot callees are XO_SEP_BUILD's names (decision 0757)
	"XO_SEPCOMP_FACTS_CONC":   {"keyed", "sepcomp ${crypto.sha256(b.freeze()"}, // the concurrent variant's facts (the default sets it; sepcomp_fact_files)
	"XO_SEPCOMP_STORE_CONC":   {"none", ""},                                    // the concurrent variant's store (the default sets it; sepcomp_store)
	"XO_SEPCOMP_SOURCE":       {"keyed", "sepcomp ${crypto.sha256(b.freeze()"}, // std modules built from source after a std edit (task #299, sepenv.xo std_near_env), set with a stored variant's facts, whose hash cache_id holds; the set follows from std's tree
	"XO_STD_NEAR":             {"none", ""},                                    // off: a std edit's miss builds the whole program, not the edited modules against a stored variant (task #299); the same program either way (TestSepcompStdBuildEdit)
	"XO_STD_NEAR_CODE":        {"keyed", "sepcomp ${crypto.sha256(b.freeze()"}, // 0: a std edit's near build builds every importer's code from source, not only the ones std's inline record names (decision 0780): sets XO_SEPCOMP_CODE, which cache_id holds
	"XO_SEPCOMP_CODE":         {"keyed", "sepcomp ${crypto.sha256(b.freeze()"}, // the narrowed code set (decision 0780, sepenv.xo std_near_env): cache_id holds it
	"XO_STD_INLINE_DEPS":      {"none", ""},                                    // std's variant build writes its inline record to this path (decision 0780, stdcache.xo); the build is the same
	"XO_SEPCOMP_DEFAULT":      {"keyed", "sepcomp ${crypto.sha256(b.freeze()"}, // separate compilation by default (decision 0388 step d): sets XO_SEPCOMP and the facts, which cache_id holds
	"XO_SEPCOMP_LLVM":         {"keyed", "sepcomp ${crypto.sha256(b.freeze()"}, // 1: the LLVM backend against std's own LLVM objects (decision 0738): sets XO_SEPCOMP, the facts and the objects' directory, which cache_id holds
	"XO_SEPCOMP_OBJS":         {"link", ""},                                    // std's object files an XO_SEPCOMP build links (decision 0388 stage 3); the binary key holds their names, sizes and times
	"XO_IFC_CACHE":            {"none", ""},                                    // std's parses from the back-end cache (decision 0380): the same trees
	"XO_FE_CACHE":             {"none", ""},
	"XO_FE_STATS":             {"none", ""},
	"XO_HEAP_REGION_STATS":    {"none", ""}, // decision 0633: the heap region release's counts on stderr
	"XO_HEAP_REGION_WORKERS":  {"none", ""}, // decision 0633: the tasks the release walks on; where xo's memory goes, not what it makes
	"XO_FE_SPEC":              {"none", ""}, // N tasks lower bodies ahead (decision 0637 stage 3; 0 or 1 off); entries replay to the same module
	"XO_FE_SPEC_WAIT":         {"none", ""}, // each body waits for the workers that lower it ahead (decision 0637 stage 3; tests)
	"XO_FE_SPEC_VERIFY":       {"none", ""}, // replays each entry made ahead over the body lowered here and compares (decision 0637 stage 3)
	"XO_FE_SPEC_DIAG":         {"none", ""}, // fe stats of what the main builder lowered itself (decision 0637 stage 3)
	"XO_LAZY_PARSE":           {"none", ""},
	"XO_DEP_LAZY":             {"none", ""}, // 0: decision 0517 off (on by default): when a dependency's bodies are checked, not what they compile to; the module check cache keys it (mod_flags)
	"XO_GET_CHECK":            {"none", ""}, // 0: xo get does not check a newly required version (decision 0517); no build reads it
	"XO_SHARED_PACK":          {"none", ""},
	"XO_COLD_PACK":            {"none", ""},
	"XO_CACHE_COMPRESS":       {"none", ""},
	"XO_CACHE_STATS":          {"none", ""}, // a summary of the build's cache file operations on standard error
	"XO_FE_BREAK":             {"none", ""},
	"XO_FE_STD_SWAP":          {"none", ""},
	"XO_FE_KEEP_DIR":          {"none", ""},
	"XO_BUILD_DIR":            {"none", ""},
	"XO_BUILD_EACH_SWEEP":     {"none", ""}, // task #1208: 0 skips xo dev build-each's main heap sweep after each build
	"XO_INLINE_REPORT":        {"none", ""},
	"XO_DEBUG_INLINE_WAVES":   {"none", ""}, // the parallel inliner's waves on standard error; order walks them one at a time: the same module
	"XO_SSA_CENSUS":           {"none", ""},
	"XO_PLAY_RECORD":          {"none", ""}, // --play only (decision 0583 (b)): std from a declaration record; the playground has no code cache and the output is byte identical
	"XO_PLAY_RECORD_OUT":      {"none", ""}, // --play only: writes the record after a check
	"XO_PLAY_TIMES":           {"none", ""},
	"XO_EMBED_BUILD_NESTED":   {"none", ""}, // decision 0663: set for embed.build's nested build, which then refuses an embed.build (an error, never other code)
	"XO_DUMP_FN":              {"none", ""}, // writes a function's SSA and MIR to a file; the code is the same
	"XO_RC_CHECK":             {"none", ""}, // decision 0322's checks: marks Reuse values in the SSA bodies every cache key hashes
	"XO_DUMP_DIR":             {"none", ""}, // where those files go
	"XO_INLINE_STRICT":        {"none", ""},
	"XO_RV_REPORT":            {"none", ""},
	"XO_ASSUME_CHECK":         {"none", ""}, // decision 0342's check, off for its --ab
	"XO_ASSUME_BREAK":         {"none", ""}, // its test's damage
	"XO_TEST_BATCH":           {"none", ""},
	"XO_TEST_CACHE":           {"none", ""}, // off: xo test runs the tests instead of replaying a stored passed run (decision 0439)
	"XO_EDGES_CACHE":          {"none", ""}, // off: xo dev edges checks std's bodies with every program instead of reading the cached std graph (decision 0381); no build reads it
	"XO_TEST_JOBS":            {"none", ""},
	"XO_TEST_ONLY":            {"none", ""},
	"XO_TEST_EXEC":            {"none", ""}, // the program a test binary runs through (decision 0571 stage 3); it runs the binary, never builds it
	"XO_TRACEBACK":            {"none", ""},
	"XO_MAX_MEM":              {"none", ""},
	"XO_WARNINGS":             {"none", ""},
	"XO_LAZY_INLINE":          {"none", ""}, // off decodes every inline hit at once; the module is the same
	"XO_KEEP_FRONT":           {"none", ""}, // 1 keeps the checker and the SSA modules alive to the build's end (decision 0352); the output is the same
	"XO_KEEP_TREES":           {"none", ""}, // 1 keeps the program's syntax trees alive through the SSA build (Checker.unparse_bodies); the output is the same
	"XO_KEEP_MODS":            {"none", ""}, // 1 keeps the SSA modules before and after inlining alive (decision 0352 step C); the output is the same
	"XO_BORROW_CHECK":         {"none", ""}, // runs the full inference too and compares; the flags are the same
	"XO_KEEP_ASM":             {"none", ""}, // writes and keeps the assembly files only
	"XO_SIZE_CAUSES":          {"none", ""}, // writes the code's bytes per cause (decision 0443); the objects are the same
	"XO_KEEP_WAT":             {"none", ""}, // writes the .wat text beside a wasm build only
	"XO_CACHE_PRUNE_BUDGET":   {"none", ""}, // how long a build prunes its caches
	"XO_PRUNE_DETACH":         {"cache", ""},
	"XO_PRUNE_FORCE":          {"none", ""}, // allows a back-end prune of the user cache below 64 MiB
	"XO_PROF_SELF":            {"none", ""}, // xo build --profile's own run of xo (no re-run)
	"XO_REPL_TIMES":           {"none", ""}, // xo repl prints each entry's build, run and type times
	"XO_PARSE_STATS":          {"none", ""}, // --phase-times lists the parses the prefetch missed
	"XO_OP_VERIFY":            {"none", ""}, // only fails a build (decision 0274 step 3); a cache hit skips the check: verify with XO_BACKEND_CACHE=off
}

// codegenFields classifies the module fields compiler/xo sets.
var codegenFields = map[string]inputClass{
	"body_ids":            {"none", ""}, // the cleanup cache's keys (XO_CHAIN_KEYS, decision 0382), which the caches hash in place of the bodies they fix
	"comp_dir":            {"none", ""}, // only in the .debug_str path slots, filled after the caches (arm64 debug.xo dw_slots_obj, 2026-10-22)
	"std_root":            {"none", ""}, // only in the .debug_str path slots, filled after the caches (arm64 debug.xo dw_slots_obj, 2026-10-22)
	"debug_info":          {"keyed", "debug=${m.debug_info}"},
	"dw_data_addrs":       {"keyed", "dwaddr=${m.dw_data_addrs}"},
	"nolibc":              {"keyed", "nolibc=${m.nolibc}"},
	"nolibc_start":        {"keyed", "nolibc=${m.nolibc}"}, // nolibc and not wasm
	"poison_frames":       {"keyed", "poison=${m.poison_frames}"},
	"race":                {"keyed", "race=${m.race}"},
	"inline_deny":         {"keyed", "deny ${m.inline_deny"},
	"passes_off":          {"keyed", "passes ${m.passes_off"},
	"passes_on":           {"bypass", "passes_changed(os)"},        // XO_PASSES' `+name` entries (decision 0465's view_proj): any entry bypasses the caches; the rc cache key also says vp=
	"reader_bodies":       {"keyed", "readers ${m.reader_bodies}"}, // the inliner decides for the DWARF readers and what only they reach differently (arm64/inline.xo release_view)
	"dump_fn":             {"keyed", "dumpfn=${m.dump_fn}"},        // XO_DUMP_FN: the code is the same, but a cached function would not be generated and dumped
	"rc_check":            {"none", ""},                            // XO_RC_CHECK: marks Reuse values in the SSA bodies every cache key hashes
	"thread_switch_only":  {"bypass", "passes_changed(os)"},        // XO_THREAD_SWITCH (decision 0397's triage filter): the caches are bypassed while it is set, as for XO_PASSES
	"thread_switch_names": {"bypass", "passes_changed(os)"},
	"jobs":                {"none", ""},                    // the tasks of may_fault's scan; its result does not depend on them
	"op_verify":           {"none", ""},                    // XO_OP_VERIFY: checks, never changes, the emitter's output
	"field_view":          {"keyed", "${if m.field_view"},  // " fview=1" in the fn and part keys (XO_FIELD_VIEW, decision 0564)
	"weak_shared":         {"keyed", "${if m.weak_shared"}, // " weak=1" in the fn and part keys (decision 0388 stage 4)
	"weak_all":            {"keyed", "${if m.weak_all"},    // " weakall=1" in the fn and part keys: std's test variant defines every function and export weak (decision 0596)
	"std_obj":             {"keyed", "${if m.weak_shared"}, // set only with weak_shared (XO_STD_OBJ), whose " weak=1" keys the parts it leaves the program's functions out of
	"sepcomp_program":     {"keyed", "${if m.weak_shared"}, // set only with weak_shared (XO_SEPCOMP): changes the entry file, which no cache holds, and the parts as weak_shared and std_store key them
	"std_store":           {"keyed", "${if m.std_store"},   // " store=1" in the part key: a part's per-function unsafe tables
	"keep_live":           {"keyed", "${if m.keep_live"},   // " keep=1" in the fn and part keys: --opt=O0 on the native backends (ADR 0777)
	"tls_ie":              {"keyed", "${if m.tls_ie"},      // " tlsie=1" in the fn and part keys: a linux shared library's initial exec thread locals (decision 0574)
	"fn_order":            {"none", ""},                    // decision 0403: the functions' order across the parts; a function's own code is the same at any position, and a part's key hashes its text, so another order is another part key by itself
}

// codegenFS are the closure's files that use the file system, with why
// that is not an input of the code generation's entries. A new one fails
// the test until it is classified here.
var codegenFS = map[string]string{
	"arm64/main.xo":             "the standalone tool's main, not linked into xo's builds",
	"llvm/main.xo":              "the standalone tool's main",
	"macho/main.xo":             "the standalone tool's main",
	"ssa/main.xo":               "the standalone tool's main",
	"wasm/main.xo":              "the standalone tool's main",
	"wasm/play.xo":              "the playground's own build",
	"check/export.xo":           "stat stamps of std's files (decision 0388): they decide whether std's records still match its files, and the records' fingerprint, in the stdx entry's key, holds the files' contents",
	"wasm/rt4.xo":               "the wasm runtime, read as program input",
	"ssa/build.xo":              "reads the program's sources (program input, in the entries' keys)",
	"ssa/expr.xo":               "reads the program's sources",
	"parser/main.xo":            "reads the program's sources",
	"parser/ast.xo":             "reads the program's sources",
	"lexer/main.xo":             "reads the program's sources",
	"check/bindmiss.xo":         "module loading: program input",
	"check/cli.xo":              "module loading: program input",
	"check/call.xo":             "a diagnostic note only (an unimported std module's file exists): no code",
	"check/deprecated.xo":       "a marker check only (a std marker's `use` names a std module whose file exists, XO0926): no code",
	"check/dump.xo":             "module loading (walked_dirs, decision 0513's walk split): program input",
	"check/cimport.xo":          "C bindings: program input",
	"check/decl.xo":             "module loading: program input",
	"check/deps.xo":             "module loading: program input",
	"check/effects.xo":          "module loading: program input",
	"check/goimport.xo":         "Go bindings: program input",
	"check/load.xo":             "module loading: program input",
	"check/main.xo":             "module loading: program input",
	"check/modcache.xo":         "the check cache itself",
	"check/modfile.xo":          "xo.mod: program input",
	"check/locate.xo":           "finds std: program input",
	"check/stmt.xo":             "module loading: program input",
	"check/timelayout.xo":       "a std constant's tree read on demand (decision 0388 stage 2 need_tree): std's sources, program input in the entries' keys",
	"cli/bind/extern_emit.xo":   "xo bind --emit/--check subcommand: reads and writes generated .xo binding files, not part of codegen cache",
	"check/query.xo":            "module loading: program input",
	"check/vouch.xo":            "module loading: program input",
	"cli/bind/cbind.xo":         "C bindings: program input",
	"cli/bind/cli.xo":           "C bindings: program input",
	"cli/bind/clang.xo":         "C bindings: program input",
	"cli/core/format/main.xo":   "the formatter's own files",
	"tzsel/tzsel.xo":            "time zone data the program embeds: program input",
	"check/embed.xo":            "embedded files (decision 0304): their digest is in the module's interface closure (iface_closures embed_digest), which keys the module check cache and front-end entries",
	"cli/cmdhelp/cmdhelp.xo":    "help text",
	"cli/cmdhelp/main.xo":       "help text",
	"macho/pelink.xo":           "the link (binary cache, self_id)",
	"macho/link.xo":             "the link (binary cache, self_id)",
	"macho/elflink.xo":          "the link (binary cache, self_id)",
	"llvm/gen.xo":               "program input",
	"wasm/gen.xo":               "program input",
	"arm64/race.xo":             "program input",
	"arm64/parallel.xo":         "the per-part spill of new cache entries into the build's work directory (decision 0418, spill_part): written, read back only by the store",
	"arm64/textspill.xo":        "a part's own text written to an unlinked file and read back by the build that wrote it (decision 0629): the text, not an input",
	"arm64/gen.xo":              "Program.text reads the parts back from textspill.xo's files (decision 0629): the build's own text, not an input",
	"ssa/fecache.xo":            "the front end cache itself",
	"ssa/rccache.xo":            "the rc cache itself",
	"cli/core/format/format.xo": "the formatter's own files",
	// compiler/wasm's --play repl (decision 0583) imports the REPL's session
	// and the semantic queries; neither is part of code generation
	"wasm/playrepl.xo":          "the playground REPL's session directory (decision 0583): the entry's program is program input",
	"cli/repl/repl.xo":          "xo repl's session directory, history and child builds: program input or none",
	"cli/semantic/defhash.xo":   "semantic queries (xo refs, def, type): no code",
	"cli/semantic/edit.xo":      "xo edit's rewrites of the user's files: no code",
	"cli/semantic/main.xo":      "semantic queries: module loading, program input",
	"cli/semantic/query.xo":     "semantic queries: module loading, program input",
	"cli/semantic/query_cmd.xo": "semantic query commands: no code",
	"cli/semantic/release.xo":   "release metadata reads: no code",
}

var (
	envRe   = regexp.MustCompile(`env\.get\("([A-Z_0-9]+)"\)`)
	fieldRe = regexp.MustCompile(`\b(?:gm|lm|mi|m)\.([a-z_]+) = `)
	fsRe    = regexp.MustCompile(`os\.fs\b|\bfs\.read|uses fs\.`)
)

func codegenRepoRoot(t *testing.T) string {
	t.Helper()
	r, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// TestCodegenInputsClassified: every environment variable compiler/xo and
// the closure read, every module field the driver sets, and every closure
// file that touches the file system is classified above, and every keyed
// one's token is in a key header (decision 0275's guard test).
func TestCodegenInputsClassified(t *testing.T) {
	root := codegenRepoRoot(t)
	cdir := filepath.Join(root, CompilerDir(root))
	mods, err := CodegenClosure(root)
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, m := range append([]string{"xo"}, mods...) {
		fs, err := moduleFiles(filepath.Join(cdir, m))
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, fs...)
	}
	var headers strings.Builder
	// xo/bcache.xo's cache_id: the identity every one of those keys starts with
	// xo/cache.xo: the binary keys, link_env_key the environment a link reads
	for _, h := range []string{"arm64/fcache.xo", "arm64/partcache.xo", "arm64/inlcache.xo", "ssa/rccache.xo", "ssa/fecache.xo", "xo/bcache.xo", "xo/cache.xo"} {
		b, err := os.ReadFile(filepath.Join(cdir, h))
		if err != nil {
			t.Fatal(err)
		}
		headers.Write(b)
	}
	main, err := os.ReadFile(filepath.Join(cdir, "xo", "main.xo"))
	if err != nil {
		t.Fatal(err)
	}
	check := func(what, name string, c inputClass, ok bool) {
		if !ok {
			t.Errorf("%s %s is not classified (internal/xotool codegen_test.go): put it in a key header or the cache bypass if it can change generated code, then classify it", what, name)
			return
		}
		switch c.class {
		case "keyed":
			if !strings.Contains(headers.String(), c.token) {
				t.Errorf("%s %s is classified keyed but no key header holds %q", what, name, c.token)
			}
		case "bypass":
			if !strings.Contains(string(main), c.token) {
				t.Errorf("%s %s is classified bypass but compiler/xo main.xo has no %q", what, name, c.token)
			}
		}
	}
	envs := map[string]bool{}
	var fsFiles []string
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		rel, _ := filepath.Rel(cdir, f)
		rel = filepath.ToSlash(rel)
		for _, m := range envRe.FindAllSubmatch(b, -1) {
			if n := string(m[1]); strings.HasPrefix(n, "XO_") {
				envs[n] = true
			}
		}
		if strings.HasPrefix(rel, "xo/") {
			for _, m := range fieldRe.FindAllSubmatch(b, -1) {
				n := string(m[1])
				c, ok := codegenFields[n]
				check("module field", n, c, ok)
			}
		} else if fsRe.Match(b) {
			fsFiles = append(fsFiles, rel)
		}
	}
	var names []string
	for n := range envs {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		c, ok := codegenEnv[n]
		check("environment variable", n, c, ok)
	}
	for _, f := range fsFiles {
		if _, ok := codegenFS[f]; !ok {
			t.Errorf("%s uses the file system and is not classified (codegenFS): say why what it reads is not an input of the code generation's cache entries, or key it", f)
		}
	}
}

// copyCodegenTree copies the closure's modules, compiler/xo, and cli/core's
// cli.xo of root's compiler into a new directory, as a tree CodegenKey
// reads.
func copyCodegenTree(t *testing.T, root string) string {
	t.Helper()
	cd := CompilerDir(root)
	mods, err := CodegenClosure(root)
	if err != nil {
		t.Fatal(err)
	}
	dst := t.TempDir()
	cp := func(rel string) {
		b, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(dst, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, m := range append([]string{"xo"}, mods...) {
		es, err := os.ReadDir(filepath.Join(root, cd, m))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range es {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".xo") {
				cp(filepath.Join(cd, m, e.Name()))
			}
		}
	}
	cp(filepath.Join(cd, "cli", "core", "cli.xo"))
	return dst
}

func appendCodegen(t *testing.T, path, s string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(s); err != nil {
		t.Fatal(err)
	}
}

// TestCodegenKeyChanges: a change to any non-test file of any closure
// module, or to the version, changes the key; a change to compiler/xo or
// to a test file does not; a `use` the closure cannot resolve fails
// closed (no key, and StampArgs sets none).
// TestCodegenKeyCoversChecker (task #2168): the check caches (module
// check entries, chk/, and std's export record, stdx/) key on cache_id,
// the code generation key, so two xos with different checkers never share
// an entry only because compiler/check, parser and lexer are in
// CodegenClosure (compiler/ssa uses compiler/check). The 0.61.0 cut's
// XO1406 on std/native/log.xo:25 came from an entry an xo with 0.60.0's
// own checker wrote (its export record dropped `uses caller` until
// 59acdc8c18), not from another xo's.
func TestCodegenKeyCoversChecker(t *testing.T) {
	root := codegenRepoRoot(t)
	mods, err := CodegenClosure(root)
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, m := range mods {
		have[m] = true
	}
	for _, m := range []string{"check", "parser", "lexer"} {
		if !have[m] {
			t.Errorf("CodegenClosure lacks compiler/%s: the check caches' key (cache_id) no longer changes with the checker; key them on the checker too (task #2168)", m)
		}
	}
}

func TestCodegenKeyChanges(t *testing.T) {
	root := codegenRepoRoot(t)
	cd := CompilerDir(root)
	tree := copyCodegenTree(t, root)
	base, err := CodegenKey(tree)
	if err != nil {
		t.Fatal(err)
	}
	if real, err := CodegenKey(root); err != nil || real != base {
		t.Fatalf("the copy's key differs from the tree's (%v)", err)
	}
	mods, _ := CodegenClosure(tree)
	for _, m := range mods {
		fs, err := moduleFiles(filepath.Join(tree, cd, m))
		if err != nil || len(fs) == 0 {
			t.Fatalf("%s: %v", m, err)
		}
		f := fs[len(fs)-1]
		orig, _ := os.ReadFile(f)
		appendCodegen(t, f, "\n// a change\n")
		if k, err := CodegenKey(tree); err != nil || k == base {
			t.Errorf("a change to %s/%s left the key (%v)", m, filepath.Base(f), err)
		}
		os.WriteFile(f, orig, 0o644)
	}
	same := func(what, rel, s string) {
		t.Helper()
		p := filepath.Join(tree, rel)
		orig, err := os.ReadFile(p)
		if err != nil {
			os.WriteFile(p, nil, 0o644)
		}
		appendCodegen(t, p, s)
		if k, err := CodegenKey(tree); err != nil || k != base {
			t.Errorf("%s changed the key (%v)", what, err)
		}
		if orig == nil {
			os.Remove(p)
		} else {
			os.WriteFile(p, orig, 0o644)
		}
	}
	same("a change to compiler/xo", filepath.Join(cd, "xo", "main.xo"), "\n// a change\n")
	same("a new test file", filepath.Join(cd, "arm64", "zz_test.xo"), "// a test\n")
	cli := filepath.Join(tree, cd, "cli", "core", "cli.xo")
	orig, _ := os.ReadFile(cli)
	os.WriteFile(cli, []byte(strings.Replace(string(orig), `pub const VERSION = "`, `pub const VERSION = "9`, 1)), 0o644)
	if k, err := CodegenKey(tree); err != nil || k == base {
		t.Errorf("a new version left the key (%v)", err)
	}
	os.WriteFile(cli, orig, 0o644)
	// fail closed
	appendCodegen(t, filepath.Join(tree, cd, "ssa", "ir.xo"), "\nuse example.com/elsewhere\n")
	if k, err := CodegenKey(tree); err == nil {
		t.Errorf("an unresolvable use gave a key %s", k)
	}
	for _, a := range StampArgs(tree, "seed") {
		if strings.HasPrefix(a, "XO_CODEGEN_KEY=") {
			t.Errorf("StampArgs set %s for a tree whose closure cannot be computed", a)
		}
	}
}

// TestStdCodeEnvListed: every variable classified keyed or bypass above
// changes generated code, so separate compilation by default (compiler/xo
// sepenv.xo, decision 0388) must build the whole program when one is set:
// each is in sepenv.xo's STD_CODE_ENV, except the separate compilation
// variables themselves: XO_SEPCOMP and its kin, and XO_SEP_BUILD,
// XO_SEP_DEPTH, XO_SEP_PGO and XO_SEP_INLINE (decisions 0757 and 0762),
// which choose the std functions a separate build compiles from source
// beside std's variants, and XO_STD_NEAR_CODE (decision 0780), which
// narrows the importers a near std build compiles from source. They leave the variants' code as it is, and in
// STD_CODE_ENV they would turn the separate build they steer into a
// whole program one (task #914: listed keyed by 9c30d5ba85 without this
// exemption, the test was red on main).
func TestStdCodeEnvListed(t *testing.T) {
	root := codegenRepoRoot(t)
	b, err := os.ReadFile(filepath.Join(root, CompilerDir(root), "xo", "sepenv.xo"))
	if err != nil {
		t.Fatal(err)
	}
	var list string
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "const STD_CODE_ENV = [") {
			list = l
		}
	}
	if list == "" {
		t.Fatal("compiler/xo sepenv.xo has no `const STD_CODE_ENV = [` line")
	}
	for n, c := range codegenEnv {
		if (c.class == "keyed" || c.class == "bypass") && !strings.HasPrefix(n, "XO_SEPCOMP") && !strings.HasPrefix(n, "XO_SEP_") && n != "XO_PASSES" && n != "XO_THREAD_SWITCH" && n != "XO_STD_NEAR_CODE" {
			if !strings.Contains(list, `"`+n+`"`) {
				t.Errorf("%s is classified %s but is not in compiler/xo sepenv.xo's STD_CODE_ENV: separate compilation would link std's default code into a build that changes it", n, c.class)
			}
		}
	}
}

// TestDriverKeyChanges: a change to a non-test file of compiler/xo
// changes the driver's key (std's variants rebuild: stdcache.xo std_id),
// a change to a backend or to a driver test file does not, and StampArgs
// stamps it.
func TestDriverKeyChanges(t *testing.T) {
	root := codegenRepoRoot(t)
	cd := CompilerDir(root)
	tree := copyCodegenTree(t, root)
	base, err := DriverKey(tree)
	if err != nil {
		t.Fatal(err)
	}
	if real, err := DriverKey(root); err != nil || real != base {
		t.Fatalf("the copy's key differs from the tree's (%v)", err)
	}
	try := func(what, rel string, changes bool) {
		t.Helper()
		p := filepath.Join(tree, rel)
		orig, err := os.ReadFile(p)
		if err != nil {
			os.WriteFile(p, nil, 0o644)
		}
		appendCodegen(t, p, "\n// a change\n")
		if k, err := DriverKey(tree); err != nil || (k != base) != changes {
			t.Errorf("%s: key changed %v, want %v (%v)", what, k != base, changes, err)
		}
		if orig == nil {
			os.Remove(p)
		} else {
			os.WriteFile(p, orig, 0o644)
		}
	}
	try("a change to compiler/xo main.xo", filepath.Join(cd, "xo", "main.xo"), true)
	try("a change to compiler/xo stdcache.xo", filepath.Join(cd, "xo", "stdcache.xo"), true)
	try("a change to compiler/arm64", filepath.Join(cd, "arm64", "emit.xo"), false)
	try("a new driver test file", filepath.Join(cd, "xo", "zz_test.xo"), false)
	found := false
	for _, a := range StampArgs(root, "seed") {
		if a == "XO_DRIVER_KEY="+base {
			found = true
		}
	}
	if !found {
		t.Errorf("StampArgs does not stamp XO_DRIVER_KEY=%s", base)
	}
}

// linkEnvNoOutput: the XO_ variables the link reads (compiler/xo ld.xo,
// compiler/macho) that do not change the linked bytes, or that reach the
// binary keys another way. Every other one goes into link_env_key
// (compiler/xo cache.xo), which the binary keys and std's half keys hold.
var linkEnvNoOutput = map[string]string{
	"XO_CACHE_STATS":        "prints the cache's counts",
	"XO_PDB_OBJ":            "0: the PDB from the image, not each object's cached part: the same bytes",
	"XO_PDB_OBJ_CHECK":      "prints the per-object DWARF check",
	"XO_PREP_CACHE":         "off: a store link decides its kept atoms afresh; a hit links the same bytes",
	"XO_RACE_RUNTIME":       "the --race runtime's path, in macho_bin_key as race_rt",
	"XO_SEPCOMP_STORE":      "std's store, in the binary key as sep_key",
	"XO_SEPCOMP_STORE_CONC": "the concurrent variant's store, in the binary key as sep_key",
	"XO_STD_STORE":          "links through std's indexed store: the parts' binary, byte for byte",
	"XO_STD_STORE_CHECK":    "also links the parts and fails on a difference",
	"XO_STD_STORE_REPEAT":   "times N more store links",
}

// TestLinkEnvKeyed: every XO_ variable the link reads is in link_env_key
// or in linkEnvNoOutput, so a new linker knob cannot leave the binary
// cache's key. 2026-11-11: XO_BRANCH_REACH was in neither key, and
// TestGoldenRunIslands' islanded link was served to the default build
// (TestDebugInfoSameCode, tiers 908 to 912; gotchas/link-env-not-in-bin-key.md).
func TestLinkEnvKeyed(t *testing.T) {
	root := codegenRepoRoot(t)
	cdir := filepath.Join(root, CompilerDir(root))
	cache, err := os.ReadFile(filepath.Join(cdir, "xo", "cache.xo"))
	if err != nil {
		t.Fatal(err)
	}
	c := string(cache)
	i := strings.Index(c, "fn link_env_key(")
	if i < 0 {
		t.Fatal("compiler/xo cache.xo has no fn link_env_key")
	}
	body := c[i:]
	if j := strings.Index(body, "\n}\n"); j >= 0 {
		body = body[:j]
	}
	files, err := filepath.Glob(filepath.Join(cdir, "macho", "*.xo"))
	if err != nil {
		t.Fatal(err)
	}
	files = append(files, filepath.Join(cdir, "xo", "ld.xo"))
	name := regexp.MustCompile(`"(XO_[A-Z0-9_]+)"`)
	seen := map[string]string{}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.xo") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(strings.TrimSpace(l), "//") {
				continue
			}
			for _, m := range name.FindAllStringSubmatch(l, -1) {
				seen[m[1]] = filepath.Base(f)
			}
		}
	}
	var names []string
	for n := range seen {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		_, quiet := linkEnvNoOutput[n]
		if !quiet && !strings.Contains(body, `"`+n+`"`) {
			t.Errorf("%s (read in %s) changes a link but link_env_key (compiler/xo cache.xo) does not hold it: add it there, or to linkEnvNoOutput with why the linked bytes are the same", n, seen[n])
		}
	}
	for n := range linkEnvNoOutput {
		if _, ok := seen[n]; !ok {
			t.Errorf("linkEnvNoOutput lists %s, which the link no longer reads", n)
		}
	}
}
