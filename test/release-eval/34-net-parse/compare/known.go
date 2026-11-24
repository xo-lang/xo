package main

import (
	"strconv"
	"strings"
)

// Differences filed as bugs: counted, not failed. Each pattern names its
// placeholder bug directory.

// known names the bug a difference matches, or "".
func known(c tcase, goF, xoF, alt []string) string {
	same := func(a, b []string) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] && a[i] != SKIP {
				return false
			}
		}
		return true
	}
	switch c.kind {
	case "jar":
		// see bugs/b89-jar-ipv6-brackets: http.parse_url drops an IPv6
		// host's brackets with no port, so the jar keys [::1] and
		// [::1]:8080 alike (Go: two hosts, the first not an IP); alt is
		// Go's answer with every such URL given its scheme's port
		if alt != nil && same(alt, xoF) {
			return "b89-jar-ipv6-brackets"
		}
	case "urlref":
		// see bugs/b90-url-ref-dot-slashes: the path is go1.26.0's
		// resolvePath, which keeps an empty element after `..`
		// (go1.26.8 and later drop it); alt is go1.26.0's path
		if len(alt) == 1 && len(xoF) > 8 && xoF[8] == alt[0] {
			return "b90-url-ref-dot-slashes"
		}
	case "mac":
		// see bugs/b91-mac-no-separator: Go 1.26's ParseMAC also takes 12,
		// 16 or 40 hex digits with no separator; Xo refuses them
		if len(goF) == 2 && goF[0] == "OK" && xoF[0] == "E" && !strings.ContainsAny(c.args[0], ":-.") {
			return "b91-mac-no-separator"
		}
	case "cron":
		// see bugs/b92-cron-tz-prefix: `TZ= ` (an empty name) is UTC in
		// robfig (time.LoadLocation("")), an error in Xo; an unknown
		// name's text quotes it (Go: unknown time zone Nowhere/City)
		spec := c.args[0]
		if strings.HasPrefix(spec, "TZ= ") || strings.HasPrefix(spec, "CRON_TZ= ") {
			if len(xoF) >= 2 && xoF[0] == "E" && strings.Contains(xoF[1], `unknown time zone ""`) {
				return "b92-cron-tz-prefix"
			}
		}
		if len(goF) == 2 && len(xoF) == 2 && goF[0] == "E" && xoF[0] == "E" {
			if i := strings.Index(goF[1], "unknown time zone "); i >= 0 {
				name := goF[1][i+len("unknown time zone "):]
				if xoF[1] == goF[1][:i]+"unknown time zone "+strconv.Quote(name) {
					return "b92-cron-tz-prefix"
				}
			}
		}
	}
	return ""
}

// knownCrash names the bug a crash or hang matches, or "".
func knownCrash(c tcase, what string) string {
	// see bugs/b87-uuid-unix-time-overflow: unix_time of a version 6 UUID
	// whose first bytes are 0x80 or 0x81 subtracts past Int's smallest
	if (c.kind == "uuid" || c.kind == "uuidbytes") && strings.Contains(what, "- 122192928000000000 does not fit Int") {
		return "b87-uuid-unix-time-overflow"
	}
	return ""
}
