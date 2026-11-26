// Package cachehome says where xo's caches go for the Go side of the
// repository (test drivers and scripts), by the rule compiler/hostpath's
// user_cache_dir follows for xo itself (decision 0772).
package cachehome

import (
	"os"
	"path/filepath"
)

// UserCacheDir is os.UserCacheDir unless $XO_CACHE_HOME names an absolute
// directory: that directory then stands where the user cache directory
// stands, and xo's caches are the directories below DIR/xo. A relative or
// empty value is not used.
func UserCacheDir() (string, error) {
	if d := os.Getenv("XO_CACHE_HOME"); d != "" && filepath.IsAbs(d) {
		return filepath.Clean(d), nil
	}
	return os.UserCacheDir()
}
