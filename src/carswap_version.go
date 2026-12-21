package main

import (
	"context"
	_ "embed"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

const carSwapRepo = "robin00795/gta6-real-car-logos"
const maxPackageHeader = 2 << 20

//go:embed carswap-release-signatures.json
var bundledCarSignatures []byte

type patchSignature struct {
	Out   string `json:"out"`
	Bytes int64  `json:"bytes"`
	SHA   string `json:"sha"`
}
type packageSignature struct {
	Asset   string           `json:"asset"`
	Size    int64            `json:"size"`
	Digest  string           `json:"digest"`
	Patches []patchSignature `json:"patches"`
}
type installedPatch struct {
	name, sha string
	size      int64
}

func validSHA(s string) bool {
	if len(s) != 64 {
		return false
	}
	_, e := hex.DecodeString(s)
	return e == nil
}
func safePatchName(s string) bool {
	return relOK(s) && path.Base(s) == s && strings.HasSuffix(strings.ToLower(s), ".carpatch")
}
func validPatchSignatures(ps []patchSignature) bool {
	if len(ps) == 0 || len(ps) > 500 {
		return false
	}
	seen := map[string]bool{}
	for _, p := range ps {
		key := strings.ToLower(p.Out)
		if !safePatchName(p.Out) || !validSHA(p.SHA) || p.Bytes <= 0 || seen[key] {
			return false
		}
		seen[key] = true
	}
	return true
}
func readPackageSignatures(r io.Reader) ([]patchSignature, error) {
	var h [16]byte
	if _, e := io.ReadFull(r, h[:]); e != nil {
		return nil, e
	}
	if string(h[:8]) != "LOGOPAK1" {
		return nil, fail("Unsupported logo package header")
	}
	n := binary.LittleEndian.Uint64(h[8:])
	if n == 0 || n > maxPackageHeader {
		return nil, fail("Logo manifest too large")
	}
	data := make([]byte, int(n))
	if _, e := io.ReadFull(r, data); e != nil {
		return nil, e
	}
	var v struct{ Patches []patchSignature }
	if e := json.Unmarshal(data, &v); e != nil {
		return nil, e
	}
	if !validPatchSignatures(v.Patches) {
		return nil, fail("Invalid logo manifest")
	}
	return v.Patches, nil
}
func installedCarPatches(root string, r Row) (map[string]installedPatch, error) {
	dir := path.Dir(r.Rel)
	manifest, e := target(root, path.Join(dir, "carswap", "logos-sauvegarde", "liste.json"))
	if e != nil {
		return nil, e
	}
	st, e := os.Lstat(manifest)
	if e != nil || !st.Mode().IsRegular() || isReparse(st) || st.Size() > 256<<10 {
		return nil, fail("Installer manifest unavailable")
	}
	f, e := os.Open(manifest)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	data, e := io.ReadAll(io.LimitReader(f, (256<<10)+1))
	if e != nil || len(data) > 256<<10 {
		return nil, fail("Cannot read installer manifest")
	}
	var v struct{ Files []struct{ Name, SHA string } }
	if e = json.Unmarshal(data, &v); e != nil || len(v.Files) == 0 || len(v.Files) > 501 {
		return nil, fail("Invalid installer manifest")
	}
	patches := map[string]installedPatch{}
	loader := false
	for _, p := range v.Files {
		n := strings.ToLower(p.Name)
		if !validSHA(p.SHA) {
			return nil, fail("Invalid installer checksum")
		}
		if n == "carswap.dll" {
			if loader || !strings.EqualFold(p.SHA, r.LocalHash) {
				return nil, fail("Loader differs from installer record")
			}
			loader = true
			continue
		}
		if !safePatchName(p.Name) {
			return nil, fail("Unexpected installer patch")
		}
		if _, ok := patches[n]; ok {
			return nil, fail("Duplicate installer patch")
		}
		file, e := target(root, path.Join(dir, "carswap", p.Name))
		if e != nil {
			return nil, e
		}
		st, e := os.Lstat(file)
		if e != nil || !st.Mode().IsRegular() || isReparse(st) {
			return nil, fail("Installed patch is missing")
		}
		// Compare the installer's recorded SHA and live file size. Do not hash
		// gigabytes of patch payloads or access the user's game archives.
		patches[n] = installedPatch{p.Name, strings.ToLower(p.SHA), st.Size()}
	}
	if !loader || len(patches) == 0 {
		return nil, fail("Incomplete installer manifest")
	}
	return patches, nil
}
func matchesCarPackage(local map[string]installedPatch, remote []patchSignature) bool {
	if len(local) != len(remote) || !validPatchSignatures(remote) {
		return false
	}
	for _, p := range remote {
		l, ok := local[strings.ToLower(p.Out)]
		if !ok || l.size != p.Bytes || !strings.EqualFold(l.sha, p.SHA) {
			return false
		}
	}
	return true
}
func carAssetSignature(a Asset, s packageSignature) bool {
	return a.Name == s.Asset && a.Size == s.Size && a.Digest != "" && strings.EqualFold(a.Digest, s.Digest) && validPatchSignatures(s.Patches)
}
func (b *checkBudget) carPackageSignature(ctx context.Context, rel Release, a Asset, deep bool) ([]patchSignature, error) {
	var known map[string]packageSignature
	_ = json.Unmarshal(bundledCarSignatures, &known)
	if p, ok := known[rel.Tag]; ok && carAssetSignature(a, p) {
		return p.Patches, nil
	}
	key := hash([]byte(a.URL + "|" + fmt.Sprint(a.Size) + "|" + a.Digest))
	var cached packageSignature
	var cache string
	if data != "" && a.Digest != "" {
		cache = filepath.Join(data, "carswap-signatures", key+".json")
		if load(cache, &cached) == nil && carAssetSignature(a, cached) {
			return cached.Patches, nil
		}
	}
	if !deep {
		return nil, fail("Package range matching is disabled")
	}
	z, e := b.remoteZip(ctx, a)
	if e != nil {
		return nil, e
	}
	f := zipNamedFile(z, "logos.pak")
	if f == nil {
		return nil, fail("Logo package missing")
	}
	rd, e := f.Open()
	if e != nil {
		return nil, e
	}
	defer rd.Close()
	patches, e := readPackageSignatures(rd)
	if e != nil {
		return nil, e
	}
	if cache != "" {
		_ = save(cache, packageSignature{a.Name, a.Size, a.Digest, patches})
	}
	return patches, nil
}
func (b *checkBudget) matchCarSwap(ctx context.Context, root string, r *Row, rs []Release, deep bool) {
	// A loader DLL can be shared by different patch releases. Its version or
	// matching hash must never be treated as the version of Real Car Logos.
	r.Installed = "Unknown"
	r.Evidence = "Installer package version not verified"
	local, e := installedCarPatches(root, *r)
	if e != nil {
		r.Status = "Version unknown / installer record"
		return
	}
	ordered := append([]Release(nil), rs...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].Tag == r.Latest {
			return ordered[j].Tag != r.Latest
		}
		if ordered[j].Tag == r.Latest {
			return false
		}
		return ordered[i].Published > ordered[j].Published
	})
	latestChecked := false
	attempts := 0
	for _, rel := range ordered {
		if rel.Draft || ctx.Err() != nil || attempts >= 8 {
			continue
		}
		for _, a := range rel.Assets {
			if attempts >= 8 || !strings.HasSuffix(strings.ToLower(a.Name), ".zip") {
				continue
			}
			attempts++
			ps, e := b.carPackageSignature(ctx, rel, a, deep)
			if e != nil {
				continue
			}
			if rel.Tag == r.Latest {
				latestChecked = true
			}
			if matchesCarPackage(local, ps) {
				r.Installed = rel.Tag
				r.Evidence = "Installer patch hashes + installed file sizes match release"
				r.Confirmed = true
				markStatus(r, true)
				if r.Update && !latestChecked {
					r.Update = false
					r.Status = "Possible update / verify package"
				}
				return
			}
		}
	}
	r.Status = "Package version unknown"
	r.Evidence = "Installer record did not match a checked release"
}
