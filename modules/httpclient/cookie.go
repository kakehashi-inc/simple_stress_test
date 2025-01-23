package httpclient

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sync"
)

type CookieJar struct {
	dir     string
	mu      sync.RWMutex
	cookies map[string][]*http.Cookie
}

func NewCookieJar(dir string) *CookieJar {
	return &CookieJar{
		dir:     dir,
		cookies: make(map[string][]*http.Cookie),
	}
}

func (j *CookieJar) SetCookies(u *url.URL, cookies []*http.Cookie) {
	j.mu.Lock()
	defer j.mu.Unlock()

	j.cookies[u.Hostname()] = cookies
	j.saveCookies(u.Hostname())
}

func (j *CookieJar) Cookies(u *url.URL) []*http.Cookie {
	j.mu.RLock()
	defer j.mu.RUnlock()
	return j.cookies[u.Hostname()]
}

func (j *CookieJar) saveCookies(domain string) error {
	domainDir := filepath.Join(j.dir, domain)
	if err := os.MkdirAll(domainDir, 0755); err != nil {
		return err
	}

	cookieFile := filepath.Join(domainDir, "cookies.txt")
	f, err := os.Create(cookieFile)
	if err != nil {
		return err
	}
	defer f.Close()

	cookies := j.cookies[domain]
	for _, cookie := range cookies {
		fmt.Fprintf(f, "%s=%s\n", cookie.Name, cookie.Value)
	}
	return nil
}
