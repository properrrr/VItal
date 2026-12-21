package main

import (
	"bytes"
	"context"
	"debug/pe"
	"encoding/hex"
	"encoding/json"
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

// Only this publisher is trusted for application updates; mod repository
// mappings cannot change it. Change at build time if the publisher chooses
// another repository before distributing the application.
const appUpdateRepo = "properrrr/VItal"
const maxAppDownload = 64 << 20

var stableAppTag = regexp.MustCompile(`^v?[0-9]+\.[0-9]+\.[0-9]+$`)

type AppOffer struct {
	Tag, Page, SHA256 string
	Asset, Checksum   Asset
}

func digestSHA256(raw string) string {
	if !strings.HasPrefix(strings.ToLower(raw), "sha256:") {
		return ""
	}
	s := strings.ToLower(raw[7:])
	v, e := hex.DecodeString(s)
	if e != nil || len(v) != 32 {
		return ""
	}
	return s
}
func officialAppAsset(a Asset, tag, name string) bool {
	u, e := url.Parse(a.URL)
	return e == nil && u.Scheme == "https" && u.Host == "github.com" && u.User == nil &&
		u.RawQuery == "" && u.Fragment == "" && a.Name == name &&
		strings.EqualFold(u.Path, "/"+appUpdateRepo+"/releases/download/"+tag+"/"+name)
}
func appOffer(rs []Release, current string) *AppOffer {
	var best *Release
	for i := range rs {
		r := &rs[i]
		if r.Draft || r.Prerelease || !stableAppTag.MatchString(r.Tag) {
			continue
		}
		cmp, ok := compareVersion(r.Tag, current)
		if !ok || cmp <= 0 {
			continue
		}
		if best == nil {
			best = r
			continue
		}
		cmp, ok = compareVersion(r.Tag, best.Tag)
		if ok && cmp > 0 {
			best = r
		}
	}
	if best == nil {
		return nil
	}
	o := &AppOffer{Tag: best.Tag, Page: releasePage(appUpdateRepo, best.Tag)}
	name := "VItal-v" + strings.TrimPrefix(best.Tag, "v") + ".exe"
	for _, a := range best.Assets {
		if officialAppAsset(a, best.Tag, name) && a.Size > 0 && a.Size <= maxAppDownload {
			o.Asset = a
			o.SHA256 = digestSHA256(a.Digest)
		}
		if officialAppAsset(a, best.Tag, name+".sha256") && a.Size > 0 && a.Size <= 4096 {
			o.Checksum = a
		}
	}
	return o
}
func (o *AppOffer) automatic() bool {
	return o != nil && o.Asset.URL != "" && (o.SHA256 != "" || o.Checksum.URL != "")
}
func officialAppHost(u *url.URL) bool {
	if u.Scheme != "https" || u.User != nil {
		return false
	}
	switch u.Host {
	case "api.github.com", "github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com", "github-releases.githubusercontent.com":
		return true
	}
	return false
}

var appHTTP = &http.Client{Timeout: 2 * time.Minute, CheckRedirect: func(r *http.Request, via []*http.Request) error {
	if len(via) > 5 || !officialAppHost(r.URL) {
		return fail("Untrusted VItal update redirect")
	}
	return nil
}}

func fetchApp(ctx context.Context, raw string, limit int64) ([]byte, error) {
	u, e := url.Parse(raw)
	if e != nil || !officialAppHost(u) {
		return nil, fail("Untrusted VItal download URL")
	}
	req, e := http.NewRequestWithContext(ctx, "GET", raw, nil)
	if e != nil {
		return nil, e
	}
	req.Header.Set("User-Agent", "VItal/"+version)
	if u.Host == "api.github.com" {
		req.Header.Set("Accept", "application/vnd.github+json")
	}
	res, e := appHTTP.Do(req)
	if e != nil {
		return nil, e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("GitHub HTTP %d", res.StatusCode)
	}
	if res.ContentLength > limit {
		return nil, fail("VItal update download exceeds size limit")
	}
	b, e := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if int64(len(b)) > limit {
		return nil, fail("VItal update download exceeds size limit")
	}
	return b, e
}
func checkAppUpdate(ctx context.Context) (*AppOffer, error) {
	b, e := fetchApp(ctx, "https://api.github.com/repos/"+appUpdateRepo+"/releases?per_page=20", 4<<20)
	if e != nil {
		return nil, e
	}
	var rs []Release
	if e = json.Unmarshal(b, &rs); e != nil {
		return nil, e
	}
	return appOffer(rs, version), nil
}
func checksumContents(b []byte, name string) string {
	// Standard sha256sum file, or a single bare SHA-256 hash.
	fields := strings.Fields(string(b))
	if len(fields) != 1 && len(fields) != 2 {
		return ""
	}
	if len(fields) == 2 && strings.TrimPrefix(fields[1], "*") != name {
		return ""
	}
	return digestSHA256("sha256:" + fields[0])
}
func validAppPE(b []byte) error {
	f, e := pe.NewFile(bytes.NewReader(b))
	if e != nil {
		return fail("Downloaded file is not a Windows executable")
	}
	defer f.Close()
	h, ok := f.OptionalHeader.(*pe.OptionalHeader64)
	if !ok || f.Machine != pe.IMAGE_FILE_MACHINE_AMD64 || h.Subsystem != 2 || f.Characteristics&0x2000 != 0 {
		return fail("Downloaded file is not a Windows x64 GUI executable")
	}
	return nil
}
func verifyAppDownload(b []byte, size int64, sha string) error {
	if sha == "" || int64(len(b)) != size || hash(b) != sha {
		return fail("VItal update failed SHA-256/size verification")
	}
	return validAppPE(b)
}
func downloadAppUpdate(ctx context.Context, o *AppOffer) ([]byte, string, error) {
	if !o.automatic() {
		return nil, "", fail("No verified automatic update asset")
	}
	// Recheck origin immediately before retrieving bytes.
	if !officialAppAsset(o.Asset, o.Tag, "VItal-v"+strings.TrimPrefix(o.Tag, "v")+".exe") {
		return nil, "", fail("Untrusted VItal release asset")
	}
	sha := o.SHA256
	if sha == "" {
		if !officialAppAsset(o.Checksum, o.Tag, o.Asset.Name+".sha256") {
			return nil, "", fail("Untrusted VItal checksum asset")
		}
		b, e := fetchApp(ctx, o.Checksum.URL, 4096)
		if e != nil {
			return nil, "", e
		}
		sha = checksumContents(b, o.Asset.Name)
		if sha == "" {
			return nil, "", fail("Invalid SHA-256 checksum file")
		}
	}
	b, e := fetchApp(ctx, o.Asset.URL, o.Asset.Size)
	if e != nil {
		return nil, "", e
	}
	if e = verifyAppDownload(b, o.Asset.Size, sha); e != nil {
		return nil, "", e
	}
	return b, sha, nil
}

// Move the old program aside, install the verified staged program, and keep a
// recoverable previous copy. All paths are created locally by the updater.
func replaceAndLaunch(target, stage, backup string, launch func(string) error) error {
	if _, e := os.Lstat(backup); !os.IsNotExist(e) {
		return fail("Backup path already exists or cannot be checked")
	}
	if e := os.Rename(target, backup); e != nil {
		return fmt.Errorf("Could not preserve previous VItal: %w", e)
	}
	if e := os.Rename(stage, target); e != nil {
		if rollback := os.Rename(backup, target); rollback != nil {
			return fmt.Errorf("Update failed; recover the previous executable from %s: %v", backup, rollback)
		}
		return fmt.Errorf("Could not install update; previous VItal restored: %w", e)
	}
	if e := launch(target); e != nil {
		// The failed launch did not start a process, so its file can be removed.
		if re := os.Remove(target); re != nil {
			return fmt.Errorf("Could not launch update; previous VItal is at %s: %v", backup, re)
		}
		if re := os.Rename(backup, target); re != nil {
			return fmt.Errorf("Could not restore VItal; previous VItal is at %s: %v", backup, re)
		}
		return fmt.Errorf("New VItal could not launch; previous version restored: %w", e)
	}
	return nil
}
func regularExe(p string) bool {
	st, e := os.Lstat(p)
	return e == nil && st.Mode().IsRegular() && !isReparse(st) && strings.EqualFold(filepath.Ext(p), ".exe")
}

// Only a syntactically valid, newer stable tag can restore the yellow notice.
// The cached tag cannot provide executable URLs or hashes.
func outstandingAppTag(tag, current string) string {
	if stableAppTag.MatchString(tag) {
		if cmp, ok := compareVersion(tag, current); ok && cmp > 0 {
			return tag
		}
	}
	return ""
}
