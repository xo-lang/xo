package arm64

import (
	"bytes"
	"context"
	"debug/elf"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestFreeBSDCrossBuilds cross builds two goldens for freebsd/amd64 and
// freebsd/arm64 (decision 0573 stage 1: cross builds only, no VM yet) and
// reads each executable: a static ELF branded FreeBSD (EI_OSABI 9), its
// entry the nolibc _start, with a TLS segment and no interpreter.
func TestFreeBSDCrossBuilds(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("cross builds two programs for two targets")
	}
	cli, err := xotool.Command()
	if err != nil {
		t.Fatal(err)
	}
	golden := filepath.Join("..", "llvm", "testdata", "golden")
	machines := map[string]elf.Machine{"freebsd/amd64": elf.EM_X86_64, "freebsd/arm64": elf.EM_AARCH64}
	for _, name := range []string{"arith", "json_sized_ints"} {
		for target, machine := range machines {
			t.Run(name+"/"+strings.ReplaceAll(target, "/", "_"), func(t *testing.T) {
				t.Parallel()
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
				defer cancel()
				bin := filepath.Join(t.TempDir(), "b")
				args := append(append([]string{}, cli[1:]...), "build", "--targets="+target, "-o", bin, ".")
				cmd := testtmp.Guard(exec.CommandContext(ctx, cli[0], args...))
				cmd.Dir = filepath.Join(golden, name)
				var stderr bytes.Buffer
				cmd.Stderr = &stderr
				if err := cmd.Run(); err != nil {
					t.Fatalf("xo %s: %v\n%s", strings.Join(args, " "), err, stderr.String())
				}
				f, err := elf.Open(bin)
				if err != nil {
					t.Fatal(err)
				}
				defer f.Close()
				if f.OSABI != elf.ELFOSABI_FREEBSD || f.Type != elf.ET_EXEC || f.Machine != machine {
					t.Errorf("header: OSABI %v, type %v, machine %v; want FreeBSD, EXEC, %v", f.OSABI, f.Type, f.Machine, machine)
				}
				tls := false
				for _, p := range f.Progs {
					switch p.Type {
					case elf.PT_INTERP:
						t.Errorf("a PT_INTERP segment: the executable is not static")
					case elf.PT_TLS:
						tls = true
					}
				}
				if !tls {
					t.Errorf("no PT_TLS segment")
				}
				syms, err := f.Symbols()
				if err != nil {
					t.Fatal(err)
				}
				start := false
				for _, s := range syms {
					if s.Name == "_start" && s.Value == f.Entry {
						start = true
					}
				}
				if !start {
					t.Errorf("the entry %#x is not _start", f.Entry)
				}
			})
		}
	}
}

// TestFreeBSDSqliteMathLinks (task #1056): a FreeBSD program links no C
// library, so the C math functions std/sqlite's math table calls (xw
// decision 251) come from Xo's cabi_winmath.xo, exported on FreeBSD as on
// Windows. Before the fix the native_sqlite* goldens did not build for
// freebsd: "link: 19 names are not defined (a static link with no C
// library): acos, acosh, ... tanh". Needs FreeBSD's headers
// ($XO_FREEBSDSYSROOT, else ~/xo-ci/fbsysroot/ARCH); skipped without them.
func TestFreeBSDSqliteMathLinks(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("cross builds std/sqlite for two targets")
	}
	cli, err := xotool.Command()
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join("..", "llvm", "testdata", "golden", "native_sqlite_math")
	for _, arch := range []string{"amd64", "arm64"} {
		t.Run(arch, func(t *testing.T) {
			t.Parallel()
			sysroot := os.Getenv("XO_FREEBSDSYSROOT")
			if sysroot == "" {
				home, _ := os.UserHomeDir()
				sysroot = filepath.Join(home, "xo-ci", "fbsysroot", arch)
			}
			if _, err := os.Stat(filepath.Join(sysroot, "usr", "include")); err != nil {
				t.Skipf("no FreeBSD %s headers at %s", arch, sysroot)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			defer cancel()
			bin := filepath.Join(t.TempDir(), "b")
			args := append(append([]string{}, cli[1:]...), "build", "--targets=freebsd/"+arch, "-o", bin, ".")
			cmd := testtmp.Guard(exec.CommandContext(ctx, cli[0], args...))
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "XO_FREEBSDSYSROOT="+sysroot)
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			if err := cmd.Run(); err != nil {
				t.Fatalf("xo %s: %v\n%s", strings.Join(args, " "), err, stderr.String())
			}
			f, err := elf.Open(bin)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			syms, err := f.Symbols()
			if err != nil {
				t.Fatal(err)
			}
			defined := map[string]bool{}
			for _, s := range syms {
				if s.Section != elf.SHN_UNDEF {
					defined[s.Name] = true
				}
			}
			for _, n := range []string{"acos", "atan2", "cosh", "log2", "pow", "tanh"} {
				if !defined[n] {
					t.Errorf("%s is not defined in the executable", n)
				}
			}
		})
	}
}

// TestFreeBSDRaceUseCLinks (task #641): a FreeBSD --race program whose
// `use c` binding calls mmap and pthread's mutexes links, with mmap
// defined in the executable (ThreadSanitizer's interceptor, which the C
// call binds to) but not exported, so libc's own mmap of /dev/pvclock under
// clock_gettime's interceptor stays in libc (it deadlocked the runtime's
// allocator on a KVM guest). Before the fix the link failed:
// "pthread_mutex_init is defined in .../xo_fbsd_stdio-....o and in
// .../libclang_rt.tsan-x86_64.a(tsan_interceptors_posix.cpp.o)" (the static
// shim was compiled into a link that takes libc dynamically). Needs
// FreeBSD's headers ($XO_FREEBSDSYSROOT, else ~/xo-ci/fbsysroot/ARCH) and
// the race runtime (lib/xo/race/freebsd-ARCH); skipped without them.
func TestFreeBSDRaceUseCLinks(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("cross builds a --race program for two targets")
	}
	cli, err := xotool.Command()
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join("..", "llvm", "testdata", "race_usec_mmap")
	for _, arch := range []string{"amd64", "arm64"} {
		t.Run(arch, func(t *testing.T) {
			t.Parallel()
			sysroot := os.Getenv("XO_FREEBSDSYSROOT")
			if sysroot == "" {
				home, _ := os.UserHomeDir()
				sysroot = filepath.Join(home, "xo-ci", "fbsysroot", arch)
			}
			if _, err := os.Stat(filepath.Join(sysroot, "usr", "include")); err != nil {
				t.Skipf("no FreeBSD %s headers at %s", arch, sysroot)
			}
			if _, err := os.Stat(filepath.Join("..", "..", "lib", "xo", "race", "freebsd-"+arch)); err != nil {
				t.Skipf("no FreeBSD %s race runtime (scripts/race-runtime.sh)", arch)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			defer cancel()
			bin := filepath.Join(t.TempDir(), "b")
			args := append(append([]string{}, cli[1:]...), "build", "--race", "--target=freebsd/"+arch, "-o", bin, ".")
			cmd := testtmp.Guard(exec.CommandContext(ctx, cli[0], args...))
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "XO_FREEBSDSYSROOT="+sysroot)
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			if err := cmd.Run(); err != nil {
				t.Fatalf("xo %s: %v\n%s", strings.Join(args, " "), err, stderr.String())
			}
			f, err := elf.Open(bin)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			syms, err := f.Symbols()
			if err != nil {
				t.Fatal(err)
			}
			defined := map[string]bool{}
			for _, s := range syms {
				if s.Section != elf.SHN_UNDEF {
					defined[s.Name] = true
				}
			}
			if !defined["mmap"] || !defined["mc_map"] {
				t.Errorf("mmap defined %v, mc_map defined %v: want both in the executable", defined["mmap"], defined["mc_map"])
			}
			dyn, err := f.DynamicSymbols()
			if err != nil {
				t.Fatal(err)
			}
			exported := map[string]bool{}
			for _, s := range dyn {
				if s.Section != elf.SHN_UNDEF {
					exported[s.Name] = true
				}
			}
			if exported["mmap"] {
				t.Error("mmap is exported: libc's own mmap (kvmclock's /dev/pvclock) would reach the interceptor")
			}
			if !exported["pthread_mutex_lock"] || !exported["thr_exit"] {
				t.Errorf("pthread_mutex_lock exported %v, thr_exit exported %v: want the other interceptors exported", exported["pthread_mutex_lock"], exported["thr_exit"])
			}
		})
	}
}
