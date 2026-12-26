package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const version = "2.4.0"

type Asset struct {
	Name, Digest string
	Size         int64
	URL          string `json:"browser_download_url"`
}
type Release struct {
	Tag        string `json:"tag_name"`
	Published  string `json:"published_at"`
	Draft      bool
	Prerelease bool
	Assets     []Asset
	Body       string
	HTMLURL    string `json:"html_url"`
}

var data string
var repoPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*/[A-Za-z0-9_][A-Za-z0-9_.-]*$`)
var reserved = regexp.MustCompile(`(?i)^(CON|PRN|AUX|NUL|COM[0-9]|LPT[0-9])(?:\.|$)`)

func hash(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func fail(s string) error  { return errors.New(s) }
func write(p string, b []byte) error {
	if e := os.MkdirAll(filepath.Dir(p), 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(p), ".vital-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(b); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(f.Name(), p)
}
func save(p string, v any) error {
	b, e := json.MarshalIndent(v, "", "  ")
	if e != nil {
		return e
	}
	return write(p, b)
}
func load(p string, v any) error {
	b, e := os.ReadFile(p)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	return json.Unmarshal(b, v)
}
func relOK(s string) bool {
	if s == "" || strings.ContainsAny(s, "\\:*?\"<>|\x00") {
		return false
	}
	for _, p := range strings.Split(s, "/") {
		if p == "" || p == "." || p == ".." || strings.HasSuffix(p, " ") || strings.HasSuffix(p, ".") || reserved.MatchString(p) {
			return false
		}
		for _, c := range p {
			if c < 32 {
				return false
			}
		}
	}
	return true
}
func target(root, rel string) (string, error) {
	if !relOK(rel) {
		return "", fail("Unsafe path: " + rel)
	}
	p := root
	for _, s := range strings.Split(rel, "/") {
		p = filepath.Join(p, s)
		info, e := os.Lstat(p)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return "", e
		}
		if info.Mode()&os.ModeSymlink != 0 || isReparse(info) {
			return "", fail("Link/reparse point: " + p)
		}
	}
	return p, nil
}
func permitted(u *url.URL) bool {
	if u.Scheme != "https" || u.User != nil {
		return false
	}
	switch u.Host {
	case "api.github.com", "github.com", "objects.githubusercontent.com", "release-assets.githubusercontent.com", "raw.githubusercontent.com", "avatars.githubusercontent.com":
		return true
	}
	return false
}

var client = &http.Client{Timeout: 12 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
	if r.URL.Host != "api.github.com" {
		r.Header.Del("Authorization")
	}
	if len(via) > 5 || !permitted(r.URL) {
		return fail("Untrusted redirect")
	}
	return nil
}}

func fetch(raw string, limit int64) ([]byte, error) {
	return fetchContext(context.Background(), raw, limit)
}
func fetchContext(ctx context.Context, raw string, limit int64) ([]byte, error) {
	u, e := url.Parse(raw)
	if e != nil || !permitted(u) {
		return nil, fail("Untrusted download URL")
	}
	r, e := http.NewRequestWithContext(ctx, "GET", raw, nil)
	if e != nil {
		return nil, e
	}
	r.Header.Set("User-Agent", "VItal/"+version)
	if u.Host == "api.github.com" {
		r.Header.Set("Accept", "application/vnd.github+json")
	}
	token := authorizeGithubRequest(ctx, r)
	if e := githubBackoffFor(u, token != ""); e != nil {
		return nil, e
	}
	res, e := client.Do(r)
	if e != nil {
		return nil, e
	}
	defer res.Body.Close()
	if res.StatusCode == 401 {
		invalidateGithubToken(token)
	}
	if e := observeGithubResponseFor(u, res, token != ""); e != nil {
		return nil, e
	}
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("%s HTTP %d", u.Host, res.StatusCode)
	}
	b, e := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if int64(len(b)) > limit {
		return nil, fail("Download too large")
	}
	return b, e
}
