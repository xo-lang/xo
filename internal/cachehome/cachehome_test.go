package cachehome

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUserCacheDir(t *testing.T) {
	sys, sysErr := os.UserCacheDir()
	dir := t.TempDir()
	for _, tc := range []struct {
		name, value, want string
	}{
		{"an absolute directory stands where the user cache directory stands", dir, dir},
		{"a slash at its end is dropped", dir + string(filepath.Separator), dir},
		{"an empty value is not used", "", sys},
		{"a relative value is not used", "cache/here", sys},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XO_CACHE_HOME", tc.value)
			got, err := UserCacheDir()
			if tc.want == sys && sysErr != nil {
				if err == nil {
					t.Fatalf("UserCacheDir() = %q, want the system's error %v", got, sysErr)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("UserCacheDir() = %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}
