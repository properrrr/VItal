// Shared with VItal's read-only FasterMP checker.
package main

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// FasterMP/FasterMP crates/larp-net/src/update.rs RELEASE_KEY.
// Rotation requires review. Never take the public key from a download.
const fasterKey = "4ff860b1fac61cad8bddc5d74929ec740df2a81506e20d71ad8309efe26e0377"
const fasterLimit = 4 << 20

type fasterManifest struct {
	Build int    `json:"build"`
	SHA   string `json:"sha256"`
	Host  string `json:"host_sha256"`
}
type signedFaster struct {
	Manifest  string `json:"manifest"`
	Signature string `json:"signature"`
}
type fasterDocument struct {
	Schema   int            `json:"schema"`
	Releases []signedFaster `json:"releases"`
}

func (s signedFaster) verify() (fasterManifest, error) {
	var m fasterManifest
	key, _ := hex.DecodeString(fasterKey)
	sig, e := hex.DecodeString(s.Signature)
	if e != nil || len(s.Manifest) > 8192 || !ed25519.Verify(key, []byte(s.Manifest), sig) {
		return m, errors.New("invalid FasterMP signature")
	}
	if json.Unmarshal([]byte(s.Manifest), &m) != nil || m.Build < 214 || m.Build > 999999999 {
		return fasterManifest{}, errors.New("invalid build")
	}
	m.SHA = strings.ToLower(m.SHA)
	m.Host = strings.ToLower(m.Host)
	for _, h := range []string{m.SHA, m.Host} {
		if b, e := hex.DecodeString(h); e != nil || len(b) != 32 || m.SHA == m.Host || h == strings.Repeat("0", 64) {
			return fasterManifest{}, errors.New("invalid DLL digest")
		}
	}
	return m, nil
}
func decodeFaster(raw []byte) (fasterDocument, []fasterManifest, error) {
	var d fasterDocument
	if len(raw) > fasterLimit || json.Unmarshal(raw, &d) != nil || d.Schema != 1 || len(d.Releases) == 0 || len(d.Releases) > 4096 {
		return d, nil, errors.New("invalid FasterMP registry")
	}
	var out []fasterManifest
	last := 0
	for _, s := range d.Releases {
		m, e := s.verify()
		if e != nil {
			return d, nil, e
		}
		if m.Build <= last {
			return d, nil, errors.New("unordered or duplicate build")
		}
		last = m.Build
		out = append(out, m)
	}
	return d, out, nil
}
func getFaster(ctx context.Context) (signedFaster, error) {
	client := http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	get := func(name string, limit int64) (string, error) {
		req, e := http.NewRequestWithContext(ctx, "GET", "https://fastermp.app/downloads/"+name, nil)
		if e != nil {
			return "", e
		}
		res, e := client.Do(req)
		if e != nil {
			return "", e
		}
		defer res.Body.Close()
		if res.StatusCode != 200 {
			return "", fmt.Errorf("%s: HTTP %d", name, res.StatusCode)
		}
		b, e := io.ReadAll(io.LimitReader(res.Body, limit+1))
		if e != nil || int64(len(b)) > limit {
			return "", errors.New("cannot read FasterMP metadata")
		}
		return string(b), nil
	}
	body, e := get("update.json", 8192)
	if e != nil {
		return signedFaster{}, e
	}
	sig, e := get("update.sig", 256)
	return signedFaster{body, strings.TrimSpace(sig)}, e
}
