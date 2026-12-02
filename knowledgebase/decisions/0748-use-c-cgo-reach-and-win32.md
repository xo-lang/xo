# 0748: `use c` reaches what cgo reaches, Win32 included (0.57)

Status: Accepted (owner, 2026-11-22: "Write the ADR and put it in 0.56";
moved to 0.57 the same day: "Hold the crosswalk work until after .56",
task #736 parked).
The scope line in Decision 6 (what `use c` does not copy from cgo) is the
lead's recommendation, open for the owner to change.

## Context

Crosswalk, porting its Go service to Xo, needs Win32 calls std does not
wrap: job objects, CreateProcess with StartupInfoEx and attribute lists,
CREATE_SUSPENDED and ResumeThread, OpenProcess, TerminateProcess,
WaitForSingleObject, Toolhelp32 snapshots, and on macOS sysctl KERN_PROC.
Go reaches all of them through golang.org/x/sys/windows and cgo.

Xo's user level escape is `use c` (decisions 0093, 0116; spec core 4.5),
native backends only, effect `ffi`. Its boundary today: scalars, Str and
Bytes (copied, or a pointer plus length parameter), flat structs by
value, and pointers to undefined structs as opaque handles. Everything
else is skipped with XO1105. 0116 ranked the gaps as "Left" with no
release: out parameters and buffers, pointers to defined structs, error
mapping, constants, callbacks, nested structs and lists. Win32 also
needs UTF-16 strings (LPCWSTR, LPWSTR) and a header that binds:
windows.h through clang's AST dump. std/native/sys_windows.xo's 144
bodiless functions (decision 0232) stay std-internal.

## Decision

`use c` grows, in 0.57.0, to reach every C function cgo can call, with
values crossing the boundary in forms the checker and the runtime keep
safe, instead of raw pointers.

1. **Out parameters.** `T *out` (a scalar or a defined struct) becomes
   an extra result: `fn f(a) -> (R, T)`. In-out (`T *io` not const)
   takes the value and returns the updated one.
2. **Buffers.** `(void *buf, size_t cap)` and `(T *buf, DWORD *len)`
   pairs bind as a Bytes result sized by the cap the caller passes;
   variable sized structures (InitializeProcThreadAttributeList,
   Toolhelp32 entries, JOBOBJECT_* infos) are Bytes with typed
   accessors generated for their fields.
3. **Pointers to defined structs.** A struct the header defines, passed
   by pointer, is copied in and out field by field (nested structs and
   fixed arrays included); a struct C must keep across calls is an
   adapter-allocated handle Xo frees on drop.
4. **Errors.** A binding annotation on the `use c` line maps a return
   to a failure: `errno`, `last_error` (Win32 GetLastError, read in the
   adapter before any other call), `zero`, `negative`, `nonzero`, giving
   `T ! CErr` with the code and the system's message.
5. **Strings and constants.** `const wchar_t *` / LPCWSTR take Str
   (converted to UTF-16, NUL terminated); `wchar_t *` out buffers return
   Str. `#define` integer constants and enum members bind as Xo
   constants. windows.h binds through `xo bind --c`, tested on
   windows/amd64 and windows/arm64 and cross compiled from the Mac with
   XO_WINSYSROOT.
6. **Not copied from cgo** (recommendation): C keeping a pointer into Xo
   memory after a call returns; Xo values that alias C memory without a
   copy (a C buffer comes back as Bytes, copied); pointer arithmetic or
   an unsafe pointer type in Xo; unions except through generated
   accessors; varargs (cgo has none either); C threads calling Xo
   closures except through 0675's worker rules (callbacks run on a
   worker, never on a foreign thread directly). Reasons below.
7. **Proof.** Crosswalk's list runs from Xo through `use c` on
   windows/amd64 and windows/arm64 (a job with KILL_ON_JOB_CLOSE kills a
   suspended-started tree; Toolhelp32 lists it; ConPTY through
   StartupInfoEx), with goldens on both, and the macOS KERN_PROC and
   getpgid calls on darwin. Tasks: Lang 1 (binding generator, adapters,
   checker), with the cross-platform process-tree std module (ask #296)
   decided separately.

## Progress

- 2026-12-01 (task #736, Lang 1), parts 1, 3 and 5 (first half):
  - Out parameters: a header carries no direction (SAL annotations vanish
    under clang), so every non-const `T *` to one number or `_Bool` is
    in-out: the Xo function takes the value C starts from and returns
    the value it left, after the C result. A pointer followed by a
    parameter named like a length (`n`, `len`, `count`, `size`, ...) is a
    buffer instead (part 2, not yet bound). The adapter returns the first
    result and keeps each later one in a thread local slot that
    `xo_<sym>_o<k>` reads (compiler/ssa c_call, a `Tuple` result).
    Deterministic record and replay skips these calls for now.
  - Pointers to defined structs: a flat struct (numbers and Bools) is
    copied in, and out again when the pointer is not const; a struct
    result reads its fields through `xo_<sym>_r<i>` or
    `xo_<sym>_o<k>_<i>`. A defined struct that is not flat (nested
    structs, arrays) is still skipped, as before.
  - `#define` integer constants: `clang -E -dD` names the header's
    object-like macros, a probe file evaluates each as a `long long`
    enumerator (a macro clang rejects is dropped and the probe retried),
    and each binds as `const NAME: Int` (compiler/cli/bind/cmacro.xo).
  - Buffers (part 2): a non-const `T *buf` before a length parameter is
    allocated by the adapter (calloc, the length's value on entry as
    the capacity in T) and returned as a Bytes copy among the extra
    results: the whole capacity for a length by value, `*len` elements
    for a `T *len` C sets, and none when `*len` comes back past the
    capacity (Win32's size-needed answer). Length names grew `cap...`,
    `cch...`, `lpcch...`, `cb...`, `lpcb...`. Variable sized structures
    (Toolhelp32 entries, JOBOBJECT_* infos) come back as these Bytes;
    their typed field accessors are still to come.
  - UTF-16 Str: a pointer whose type as written reaches wchar_t,
    char16_t or char32_t through its typedefs (clang's qualType, kept
    beside the desugared typedef map) is a wide string, its unit size
    from the resolved base (2 or 4). Const parameters are Str (NUL added,
    or a unit count for a length after), const results are Str, and
    non-const buffers come back as Str up to the first NUL. The adapter
    carries UTF-8 to UTF-16/32 and back (U+FFFD for malformed input) only
    when a function needs it.
  - Goldens: use_c_outparams, use_c_structp, use_c_consts,
    use_c_buffers, use_c_wide (arm64 and LLVM backends on the Mac). The
    shipped sqlite binding does not change.
  - Part 4 syntax (owner, 2026-12-01, xw decision #567): a repeated
    `fails "F"... on zero|negative|nonzero|value N errno|last_error|result`
    clause on the `use c` line; the named functions return `T ! CErr`.
  - Errors (part 4, xw decision #567): the parser reads each `fails`
    clause into the UseDecl (AST codec v14), and the checker passes them
    to the binder in the binding's key (after the effects, as
    `#fails=...`, since the build splits the key at `|`). The binder
    checks each name (XO1109 through `// fails-error:` lines of the
    declaration file), declares the C call as `fails_raw_F` with three
    more results (failed, code, message), and writes `CErr` and a
    wrapper `pub fn F(...) -> T ! CErr` after a `// xo-bind-c: bodies`
    mark; the checker parses the part after the mark as a file of its
    own (`PATH#fails`, ordinary Xo functions for ssa). The adapter tests
    the result, reads errno or GetLastError before `xo_c_leave`, and
    formats the message (strerror, FormatMessageW in UTF-8 on Windows).
    A handle result among a tuple's results now lowers to `H?` as a lone
    one did. Golden use_c_fails (arm64, LLVM); cmd/xo
    TestUseCFailsErrors.
  - Part 2 accessors (task #736, 2026-12-01): each struct the header
    itself defines gets `TAG_size()` and a getter and (unless const) a
    setter over `Bytes` for each number, Bool or char array field,
    through nested structs, named unions and fixed arrays (one Int index
    per dimension). The adapter copies the buffer into a zeroed struct
    and reads or sets the field in C, so layout is the target's; a short
    buffer reads zero and an out of range index reads zero and sets
    nothing. At most 400 accessors per struct (windows.h's CONTEXT);
    a name clash is listed as skipped. A tagged struct defined inside
    another (sysctl.h's `struct eproc`) is collected as a record of its
    own. Golden use_c_access (arm64, LLVM).
  - Part 7 `in` clauses (owner, 2026-12-01, xw decision #570, answering
    ask #569): `in "F"... N...`, repeated like `fails`, names 1-based
    positions of pointer parameters C only reads; non-const pointers
    stay outputs by default (as bindgen and Swift; a missed `in` fails
    safe). Such a parameter binds as if const: a View before a count,
    Bytes before a length (NULL when empty), a lone number copied in, a
    struct copied in. The clauses go in the binding key after `#fails=`
    as `#in=names:positions;...` and the AST (codec v15); a name the
    header lacks, a position past the parameters or one that is not a
    pointer is XO1110 through `// in-error:` lines. Inferring `in` from
    Windows SAL annotations is a possible later task, not now. Golden
    use_c_in (arm64, LLVM); cmd/xo TestUseCInErrors; parser tests.
  - Darwin proof (part 7): cmd/xo TestUseCKernProcDarwin reads the
    process's KERN_PROC entry with sysctl (`in "sysctl" 1 5`, the MIB a
    View) through kinfo_proc's accessors (p_pid, eproc's e_ppid and
    e_pgid, p_comm) and checks them against getpid, getppid, getpgid and
    getpgrp from unistd.h. It found that unistd.h declares unwhiteout,
    which libSystem does not export: darwin `use c` links now pass
    `-Wl,-dead_strip` (gotchas/use-c-darwin-header-symbol-not-exported.md).
  - Part 8, windows.h (task #736, l736f): a `use c` header for a
    Windows target is bound for that target from any host (clang's
    `--target` and the XO_WINSYSROOT headers), with LLP64 widths (`long`
    is 32 bits). An umbrella header with no declarations of its own
    (windows.h) binds every header it includes outside the C library's
    directories. A length name no longer matches inside `...Name`
    (lpFileName), and the parameter after a buffer is never a buffer
    itself (CryptEncrypt). The adapter is compiled with
    `-ffunction-sections -fdata-sections` and marked by a `.xocgc`
    section, so the PE linker drops what the program does not call
    (compiler/macho/pestrip.xo `coff_cgc`); clang then writes a COFF
    bigobj (past 65279 sections), which the PE reader now reads.
    cmd/xo TestWindowsArm64UseCCrossBind.
  - Handles, local umbrellas and macro calls (owner, 2026-12-01, xw
    decision #572):
    - A typedef chain ending in non-const `void *` whose name does not
      start with P or LP is an opaque handle type named after it
      (HANDLE: `Handle`, HPCON: `Hpcon`). A result is `H?` (None for
      NULL), a parameter takes `H?` (None passes NULL), and a pointer to
      one with no length after it (PHANDLE, `HPCON *`) is an out handle:
      an extra `H?` result. PVOID and LPVOID are unchanged. cmd/xo
      TestUseCHandleTypedef.
    - A local header with no declarations of its own binds what its
      includes declare outside the C library, and its own macros (a
      `w.h` of windows.h and tlhelp32.h). cmd/xo TestUseCLocalUmbrella.
    - A macro body may hold commas, so one that calls a function-like
      macro (PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE) binds when clang
      evaluates it to a constant.
    - A flat struct's field may be a handle typedef: it copies as `H?`
      (PROCESS_INFORMATION's hProcess). cmd/xo TestUseCHandleTypedef.
  - Allocated blocks (owner, 2026-12-01, xw decision #573; replaces
    #572 item 3): a pointer to a struct the header declares but does not
    define, followed later by a pointer to a size
    (InitializeProcThreadAttributeList's lpAttributeList ... lpSize), is
    an allocator. The adapter calls once with NULL for the size,
    allocates that many zeroed bytes, calls again, and returns the block
    as the handle type (`T?`, None when C gives no size). The type is
    documented `@c_owned`: Xo frees the block at its last release
    (llrt cabi.xo cffi_owned). A function that returns such a pointer is
    skipped, since Xo cannot free C's memory. An `in` position whose C
    type is `void *` also takes a handle of the binding, passed as the
    pointer itself (UpdateProcThreadAttribute's lpValue is the HPCON):
    the form `f_<handle>` takes `H?` there and the length after it as a
    number; the Bytes form keeps the plain name. cmd/xo
    TestUseCAllocator.
  - Nullable flat struct pointers (owner, 2026-12-01, xw decision
    #575): `nullable "F"... N...`, repeated like `in` and `fails`, names
    1-based positions of pointers to flat structs (structp and inout)
    that take `S?`; None passes NULL, others stay `S` (copied). The
    declaration is a raw call `null_raw_F` (or `fails_raw_F`) taking a
    presence word and the struct; a wrapper after the bodies mark
    matches the option, and the adapter passes `some ? &s : NULL`. Key
    `#null=names:positions;...` after `#in=`, AST codec v16. A name the
    header lacks, a position past the parameters or a parameter that is
    not a flat struct pointer is XO1112 through `// nullable-error:`
    lines (a position that is not a struct pointer is the `in` clause's).
    cmd/xo TestUseCNullable, TestUseCNullableErrors.
  - Nullable number pointers (lead overnight call 2026-12-02, xw
    decision #577, extending #575; the owner may reverse it): a lone
    number pointer (scalarp: no length after it) that an `in` clause
    names may also be a `nullable` position and takes `N?`; Some(n)
    passes a pointer to a copy of n, None passes NULL, through the same
    presence word and wrapper as the struct case. Found by TestUseCWin32
    on Windows amd64: UpdateProcThreadAttribute's lpReturnSize is
    "reserved and must be NULL", `in` passed &0, the attribute was
    refused and cmd.exe started without the pseudo console, so the
    ConPTY read never ended. ~/xo-lead/notes/xo-lang-1/736-null-scalar.md
    (private notes). cmd/xo TestUseCNullable's np_num.
  - Nullable wide strings (lead task #1126, 2026-12-02, extending
    #577): a const wide string (`const wchar_t *`, LPCWSTR; kinds wstr
    and wstrn) may be a `nullable` position and takes `Str?`; Some(s)
    passes the UTF-16 (UTF-32) copy as before, Some("") an empty string,
    None NULL (and a length of 0 for wstrn), through the same presence
    word and wrapper. cmd/xo TestUseCNullable's np_wlen.
  - Owned struct blocks (owner, 2026-12-01, xw decision #574; not
    Bytes, xo-lang-1 note 736-struct-bytes.md): a pointer parameter to
    a struct the header defines that is not flat (SECURITY_ATTRIBUTES,
    STARTUPINFOW) binds as an Xo owned block of C memory: the struct's
    handle type (`@c_owned`), taken as `H?` (None passes NULL).
    `TAG_new()` makes a zeroed block of sizeof the struct, freed at its
    last release. A defined struct whose first member is such a struct
    (STARTUPINFOEXW) is owned too, with its own `TAG_new()` (its larger
    size), and passes where C takes the inner pointer: the form
    `f_<outer>` of each function taking the inner one
    (`create_process_w_startupinfoexw`). Accessors read and set fields
    in the block: numbers, Bools, char arrays (Str) and array elements,
    through nested structs, and handle fields as `H?`. A setter of a
    field that holds an owned handle (lpAttributeList) keeps a reference
    to the handle it stores, in a word past the struct, dropped when the
    field is set again or the block is freed (cabi.xo cffi_keep,
    cffi_drop); such a field has no getter. Reason: the program's last
    use of the attribute list is often that setter, and reference
    counting would free the list before CreateProcessW reads it. Pointer
    fields that are not handles have no accessors and stay as C leaves
    them. Functions returning a pointer to a defined struct stay
    skipped. Flat structs keep #572 item 2 (copied). cmd/xo
    TestUseCOwnedStruct, which fails without the kept reference.
  - Win32 inputs (task #736, 2026-12-01): an `in` `void *` with no
    length after it (CreateProcessW's lpEnvironment) is `Bytes`, NULL
    when empty, and takes no handle forms; an `in` size pointer is never
    an allocator's size (UpdateProcThreadAttribute's lpReturnSize stays
    a number); a parameter named `nNumberOf...` is a length (ReadFile's
    nNumberOfBytesToRead, so its buffer binds); and a `WCHAR` or
    `wchar_t` array field (PROCESSENTRY32W's szExeFile) reads and sets
    as a Str, converted from and to UTF-8 and cut to leave a NUL, in
    owned blocks and over Bytes. cmd/xo TestUseCAllocator,
    TestUseCWideField.
  - Left: nullable flat struct pointers (#572 item 2's `S?`: clang
    gives no nullability, so a const flat struct pointer stays `S`),
    and the Win32 proof goldens on windows/amd64 and arm64 (Job
    KILL_ON_JOB_CLOSE, CREATE_SUSPENDED, Toolhelp32, ConPTY through
    StartupInfoEx).

## Consequences

- User code reaches Win32, libc and any C library the way Go programs
  do, under `uses ffi` (or a vouched narrower set, spec 4.2), so the
  effect and capability checks still say which code can do it.
- Every call is an adapter copy at the boundary: slower than cgo for
  big buffers passed many times, never unsafe for Xo's memory.
- `use c` needs clang and, for Windows, the Windows SDK headers in the
  sysroot when cross compiling (already required by the Windows target).
- Native record and replay of C calls (0116 Left item 1) rides on the
  native recorder (0.56, #725), since copied boundary values are what
  makes C calls recordable.

## Alternatives

- **Everything cgo allows, raw pointers included.** Rejected (scope
  line 6): a pointer C keeps or writes later breaks Xo's memory model
  and fibers (a fiber's stack moves and is reused; values are reference
  counted, so C holding one is a leak or a use after free), the race
  detector and replay cannot see writes through it, and an agent writing
  Xo gets the checker's guarantees only if the boundary is typed.
- **A public raw Win32 module like x/sys/windows (mkwinsyscall).**
  Rejected: a large Windows-only surface to keep stable that duplicates
  this ADR; decision 0232 keeps sys_windows internal.
- **Only cross-platform std modules, no raw reach.** Kept for common
  needs (ask #296) but not alone: a program always meets one call std
  does not wrap.
