package cookiejar

// Added for tests/34-net-parse: Go's own unexported setCookies and
// cookies, which take the time as a parameter (the exported methods pass
// time.Now()). jar.go and punycode.go are go1.26.11's, unchanged but for
// the import path of net/http/internal/ascii (copied to ascii/).

import (
	"net/http"
	"net/url"
	"time"
)

func (j *Jar) SetCookiesAt(u *url.URL, cookies []*http.Cookie, now time.Time) {
	j.setCookies(u, cookies, now)
}

func (j *Jar) CookiesAt(u *url.URL, now time.Time) []*http.Cookie {
	return j.cookies(u, now)
}
