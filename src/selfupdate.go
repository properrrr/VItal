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
// recoverable previous copy until successful GUI startup. All paths are created locally by the updater.
func replaceAndLaunch(target, stage, backup string, launch func(string) error) error {
	return replaceAndLaunchTo(target, stage, backup, target, launch)
}

func replaceAndLaunchTo(target, stage, backup, destination string, launch func(string) error) error {
	if destination != target {
		if _, e := os.Lstat(destination); !os.IsNotExist(e) {
			return fail("Latest VItal filename already exists; no files were replaced")
		}
	}
	if _, e := os.Lstat(backup); !os.IsNotExist(e) {
		return fail("Backup path already exists or cannot be checked")
	}
	if e := moveNoReplace(target, backup); e != nil {
		return fmt.Errorf("Could not preserve previous VItal: %w", e)
	}
	if e := moveNoReplace(stage, destination); e != nil {
		if rollback := moveNoReplace(backup, target); rollback != nil {
			return fmt.Errorf("Update failed; recover the previous executable from %s: %v", backup, rollback)
		}
		return fmt.Errorf("Could not install update; previous VItal restored: %w", e)
	}
	if e := launch(destination); e != nil {
		// The failed launch did not start a process, so its file can be removed.
		if re := os.Remove(destination); re != nil {
			return fmt.Errorf("Could not launch update; previous VItal is at %s: %v", backup, re)
		}
		if re := moveNoReplace(backup, target); re != nil {
			return fmt.Errorf("Could not restore VItal; previous VItal is at %s: %v", backup, re)
		}
		return fmt.Errorf("New VItal could not launch; previous version restored: %w", e)
	}
	return nil
}

// A successful GUI startup proves that the replacement can open. Remove
// only backups belonging to this exact executable path whose bytes match
// a genuine updater helper with a ready marker. Older updater versions used
// the same convention, so this also cleans up their leftovers when possible.
var versionedAppName = regexp.MustCompile(`(?i)^VItal-v[0-9]+\.[0-9]+\.[0-9]+\.exe$`)

func latestAppPath(target, tag string) string {
	if !versionedAppName.MatchString(filepath.Base(target)) || !stableAppTag.MatchString(tag) {
		return target
	}
	next := filepath.Join(filepath.Dir(target), "VItal-v"+strings.TrimPrefix(tag, "v")+".exe")
	if strings.EqualFold(target, next) {
		return target
	}
	return next
}

type updatePaths struct {
	Target, Destination string
}

var updateHelperName = regexp.MustCompile(`^apply-[0-9]+$`)

func cleanUpdateBackups(target, root string) {
	if !regularExe(target) {
		return
	}
	current, e := fileHash(target)
	if e != nil {
		return
	}
	rootInfo, e := os.Lstat(root)
	if e != nil || !rootInfo.IsDir() || isReparse(rootInfo) {
		return
	}
	entries, e := os.ReadDir(root)
	if e != nil {
		return
	}
	for _, ent := range entries {
		if !updateHelperName.MatchString(ent.Name()) || !ent.IsDir() {
			continue
		}
		info, e := ent.Info()
		if e != nil || isReparse(info) {
			continue
		}
		dir := filepath.Join(root, ent.Name())
		oldTarget := target
		receipt := updatePaths{}
		if e := load(filepath.Join(dir, "paths.json"), &receipt); e != nil {
			continue
		}
		renamed := receipt.Target != "" && receipt.Destination != "" && !strings.EqualFold(receipt.Target, receipt.Destination)
		if renamed {
			if !strings.EqualFold(receipt.Destination, target) ||
				!strings.EqualFold(filepath.Dir(receipt.Target), filepath.Dir(target)) ||
				!versionedAppName.MatchString(filepath.Base(receipt.Target)) ||
				!versionedAppName.MatchString(filepath.Base(target)) {
				continue
			}
			if _, e := os.Lstat(receipt.Target); !os.IsNotExist(e) {
				continue
			}
			oldTarget = receipt.Target
		}
		backup := oldTarget + ".previous-" + ent.Name() + ".exe"
		helper := filepath.Join(dir, "helper.exe")
		if !regularExe(backup) || !regularExe(helper) {
			continue
		}
		ready, e := os.Lstat(filepath.Join(dir, "ready"))
		if e != nil || !ready.Mode().IsRegular() || isReparse(ready) || ready.Size() != 5 {
			continue
		}
		marker, e := os.ReadFile(filepath.Join(dir, "ready"))
		if e != nil || string(marker) != "ready" {
			continue
		}
		if _, e := os.Lstat(filepath.Join(dir, "error.txt")); !os.IsNotExist(e) {
			continue
		}
		old, e := fileHash(backup)
		if e != nil || old == current && !renamed {
			continue // No proven replacement; preserve recovery copy.
		}
		h, e := fileHash(helper)
		if e == nil && h == old {
			// A locked backup can be retried on the next startup.
			_ = os.Remove(backup)
		}
	}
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
