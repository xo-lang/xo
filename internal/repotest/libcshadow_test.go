package repotest

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// TestLibcShadowedNames (task #1613): the ELF linker's LIBC_SHADOWED
// (compiler/macho elflink.xo) names every C function std/native/llrt
// cabi_libc.xo defines, but its libgcc helpers. A dynamic link against
// glibc with a `use c` binding takes glibc's definition of each of them
// over std's weak one; a name cabi_libc gains and the list lacks would
// pair std's implementation with glibc's (std's free for glibc's blocks).
func TestLibcShadowedNames(t *testing.T) {
	src, err := os.ReadFile(filepath.Join(root, "std", "native", "llrt", "cabi_libc.xo"))
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, m := range regexp.MustCompile(`(?m)^fn ([A-Za-z_0-9]+)\(`).FindAllStringSubmatch(string(src), -1) {
		if m[1] != "__udivti3" && m[1] != "__umodti3" {
			want = append(want, m[1])
		}
	}
	link, err := os.ReadFile(filepath.Join(root, "compiler", "macho", "elflink.xo"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^const LIBC_SHADOWED = "([^"]*)"`).FindStringSubmatch(string(link))
	if m == nil {
		t.Fatal("elflink.xo: no LIBC_SHADOWED")
	}
	got := strings.Fields(m[1])
	sort.Strings(want)
	sort.Strings(got)
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("LIBC_SHADOWED:\n got %v\nwant %v (cabi_libc.xo's functions but __udivti3, __umodti3)", got, want)
	}
}
