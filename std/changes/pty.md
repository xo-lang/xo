# std/pty changes

## 2026-12-17: test: the Windows ConPTY as a golden

- Kind: test
- Commit: this push
- Found by: task #2399 (decision 0691): the feature audit named std/rt/pty_windows_test.go, which the Go backend's removal took away, and the native ConPTY's Windows check program was never committed
- Go reference: none (creack/pty has no Windows pty)
- Measured: no speed claim
- Test: internal/llvm/testdata/golden/pty_conpty (want_windows.txt; 1 ok on the Windows amd64 host)

The golden runs the check program's cases on Windows: open gives an empty slave path, size returns what was last set,
set_raw changes nothing, close twice is no error, a child's output reads to the end with its exit status, a write reaches
the child as typed input, start with a size, and a read past its deadline is Timeout. The audit's close-ends-a-read and
output-before-the-first-read items now name their std/pty_test.xo cases.

## 2026-12-06: test: the fuzz harness as a property

- Kind: test
- Commit: this push
- Found by: task #1543 (decision 0764 stage F)
- Go reference: github.com/creack/pty v1.1.24's Winsize (uint16 fields)
- Measured: no speed claim
- Test: std/pty_test.xo "std/pty keeps a size's low 16 bits and carries raw bytes and cooked lines through cat, as creack/pty and the line discipline (task #1543)"

internal/stdtest/ptyfuzz_test.go's cases (sizes of any Int, raw bytes of every value, printable cooked lines) are now a
property `xo test --fuzz --real` runs and shrinks; the module's behavior is unchanged.

## 2026-11-24: feature: effects kept in a --ring binary's effect ring

- Kind: feature
- Commit: this push
- Found by: task #844 (spec core 11.3)
- Go reference: none
- Measured: no speed claim
- Test: internal/stdtest TestNativeCrashBundleRing

In a binary built with `xo build --ring` and run with `XO_RING=N`, pty reads, writes and resizes are kept in the effect ring as a
recording keeps them (fxrec.keeping where the module asked fxrec.recording); std/changes/prelude.md has the
feature. No change without `--ring`.

## 2026-11-22: perf: a Linux read with no deadline waits in the kernel

- Kind: perf
- Commit: this commit
- Found by: task #739 (xw decision #298 option B: std/pty's echo against creack/pty's default, a blocking master, 1.18 to 1.46 of Go)
- Go reference: creack/pty v1.1.24's default master (its ioctls call os.File.Fd, which leaves reads blocking in read(2))
- Test: "a deadline set while a read waits ends the read" (std/pty_test.xo) with the close and cancel tests, which a kernel wait must still end ("close ends a read waiting in another task" failed 3 of 3 with `--real` on linux/arm64 before the read held the descriptor)
- Shipped in: not yet released

On Linux a `Pty.read` with no deadline that finds nothing now waits in ppoll(2) for the master in 10 ms slices, the worker's slot handed off while it blocks (decision 0675), instead of parking on the poller: the echo wakes the reading thread itself, with no poller wake or thread switch in between. Between slices it ends on a close or a cancel and goes back to the poller once a deadline is set. `xo bench --ab` on linux/arm64 host 1, bench/perf/pty echo (20,000 round trips through /bin/cat): wall 1244 to 1093 ms (0.879, 95% interval 0.821 to 0.893), CPU 611.1 to 341.9 ms (0.559). The wait and the read after it hold the descriptor open (a close in another task frees it as the last reader leaves): a close under a ppoll otherwise made the next read fail with EBADF on linux/arm64. On linux/amd64, 10 rounds: 2,316 to 2,481 ms, against main's 2,679 to 2,958 and creack/pty's 2,373 to 2,538.

## 2026-11-22: perf: Linux starts a child without copying the parent's page tables

- Kind: perf
- Commit: this commit
- Found by: task #705 (std/pty's spawn row, 1.096 of creack/pty on host 2; in a C bench on linux/amd64 fork costs grow with the heap: 171 to 596 ms for 300 children from 0 to 64 MB, vfork about 150 ms at every size)
- Go reference: Go's syscall.forkExec on Linux (CLONE_VFORK|CLONE_VM)
- Test: golden proc_spawn_heap_flat (100 children before and after a 256 MB heap; fails on the fork build: 19 to 20 ms then 100 to 107 ms on host 2); the proc, pty, cmd and signal goldens on linux/arm64 and linux/amd64
- Shipped in: not yet released

The native runtime's Linux spawn (std/native/llrt/spawnchild.xo, used by `os.proc` and `pty.start`) clones the child with CLONE_VM|CLONE_VFORK on its own 64 KiB stack, every signal blocked across the clone and handled signals reset in the child before exec. `xo bench --ab` on linux/arm64 host 1, golden proc_spawn_heap_flat: wall 0.714 (232.2 to 165.7 ms), CPU 0.69. On linux/amd64 300 pty spawns went from 224 to 232 ms to 194 to 199 ms, against creack/pty's 199 to 203 ms.

## 2026-11-22: fix: tasks opening and closing ptys at once no longer close each other's descriptors (native backend)

- Kind: fix
- Commit: this commit
- Found by: task #705, the stress program (std/evidence/pty/stress)
- Go reference: none (creack/pty closes an os.File once)
- Test: golden pty_tasks_descriptors (8 tasks, 1000 opens each: failed with "open pty: bad file descriptor" in 2 of 3 runs, passes 3 of 3 now)
- Shipped in: not yet released

`Pty.close` closed the master's descriptor twice: the poller's record closed it, then close closed the number again, and a pty, pipe or file another task had opened under that number in between was closed under it. Its next call failed (`bad file descriptor`, `device not configured`, `fork/exec: operation not permitted`) or a spawn waited forever. Also on macOS an open of /dev/ptmx that the kernel fails with errno -6 under churn (about 1 in 3000, a Go program sees it too) is tried again (gotchas/pty-darwin-ptmx-negative-errno.md).

## 2026-11-22: fix: a read's max error says the same on the Go backend

- Kind: fix
- Commit: this commit
- Found by: task #705, the feature audit (std/evidence/pty/features.md)
- Go reference: none (Xo's own bound)
- Test: std/rt TestPtyReadMaxMessage (failed with "read: max is 0 to 1 MiB", passes now); std/pty_test.xo "a read's max is 0 to 1 MiB"
- Shipped in: not yet released

A `read` with a max outside 0 to 1048576 is an `Io` error reading `read: max N is not 0 to 1048576` on every backend; the Go backend said `read: max is 0 to 1 MiB`. New tests cover a canceled task's read (Canceled), kill_group reaching the child's session, and inherit_size, make_raw and restore on a program's own terminal (golden pty_own_terminal).
## 2026-11-22: feature: std/pty on Windows on the Go backend

- Kind: feature
- Commit: this commit
- Found by: task #704, decision 0740 stage 2
- Go reference: none (creack/pty has no Windows pty); os/exec's command line and environment block rules
- Test: std/rt TestPtyWindowsOutputThenEnd, ExitCode, Write, Size, ControllingOnly, ReadDeadline: 6 pass on Windows amd64
- Shipped in: not yet released

The Go backend's std/pty works on Windows as the native one does: a pseudo console, a child started with it by CreateProcessW (os/exec cannot attach one), reads with deadlines through a reader goroutine, and the pipe's end after the child's exit and 100 ms of quiet output.

## 2026-11-22: feature: std/pty on Windows over a ConPTY (native backend)

- Kind: feature
- Commit: this commit
- Found by: task #704, decision 0740 stage 2
- Go reference: github.com/creack/pty v1.1.24 has no Windows pty; the ConPTY calls follow Microsoft's CreatePseudoConsole documentation
- Test: a Windows amd64 check program (open, set_size then size, start with output then end, exit code, write reaching the child, start with a size, ControllingOnly, read deadline): 8 pass
- Shipped in: not yet released

`pty.open`, `pty.spawn` and `pty.start` work on Windows on the native backend: the Pty is a pseudo console (CreatePseudoConsole over two pipes), a child gets it with PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE, and reads end after the child exits and its last output is out. The slave path is empty, `size` returns what was last set, and `set_raw` changes nothing. The Go backend on Windows still returns the `Io` error.

## 2026-11-22: fix: a close from another task ends a pending read on the Go backend

- Kind: fix
- Commit: this commit
- Found by: task #705, porting creack/pty v1.1.24's io_test.go TestReadClose
- Go reference: creack/pty TestReadClose (a close interrupts an outstanding read)
- Test: std/rt TestPtyCloseEndsRead (failed on darwin with "read: bad file descriptor", passes now); std/pty_test.xo "close ends a read waiting in another task"
- Shipped in: not yet released

On the Go backend, `read` waiting while another task closed the Pty returned an `Io` error (Linux: use of a closed file; macOS and FreeBSD: bad file descriptor, and the wait loop could poll a descriptor number reused by another file). It now returns none, the end, as the native backends do. std/pty_test.xo also ports creack's TestOpenByName, TestReadWriteText and TestReadWriteControls.

## 2026-11-22: feature: std/pty, pseudo-terminals and a child with a controlling terminal

- Kind: feature
- Commit: this commit
- Found by: task #691 (xw's password login needs ssh to read from a terminal the program holds), decision 0740
- Go reference: github.com/creack/pty v1.1.24 (Open, Start, StartWithSize, Getsize, Setsize, InheritSize) and golang.org/x/term (MakeRaw, Restore)
- Test: std/pty_test.xo (creack's open, start, read and write, size, and controlling-terminal tests, plus ControllingOnly, raw mode, deadlines, output written before the first read, and the refusals), `xo test --real --std-module=pty`; std/rt's TestPtyOutputBeforeFirstRead for the Go backend
- Shipped in: not yet released

`pty.open` opens a master and slave pair, `pty.spawn` and `pty.start` run a child in a new session with the slave as its controlling terminal (on its standard streams too with `Attach.All`, or only as /dev/tty with `Attach.ControllingOnly`), and the Pty reads, writes, resizes and switches raw mode. Linux, macOS and FreeBSD, native and Go backends; Windows and wasm return an `Io` error from `open`.
