package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func realCarRelease(t *testing.T, tag string) Release {
	t.Helper()
	var all map[string]packageSignature
	if e := json.Unmarshal(bundledCarSignatures, &all); e != nil {
		t.Fatal(e)
	}
	p := all[tag]
	if !validPatchSignatures(p.Patches) {
		t.Fatal("bad official signature", tag)
	}
	return Release{Tag: tag, Assets: []Asset{{Name: p.Asset, Size: p.Size, Digest: p.Digest, URL: "https://github.com/" + carSwapRepo + "/releases/download/" + tag + "/" + p.Asset}}}
}
func TestRealCarLogosInstalled17(t *testing.T) {
	var all map[string]packageSignature
	if e := json.Unmarshal(bundledCarSignatures, &all); e != nil {
		t.Fatal(e)
	}
	old, newest := all["v1.7"], all["v1.8"]
	if len(old.Patches) != 39 || len(newest.Patches) != 39 {
		t.Fatal("wrong official manifests")
	}
	root := t.TempDir()
	local(t, root, "mods/carswap.dll", "unchanged loader fixture")
	loaderSHA := hash([]byte("unchanged loader fixture"))
	files := []map[string]any{{"name": "carswap.dll", "sha": loaderSHA, "saved": false}}
	// Sparse local fixtures model the installer record and actual file lengths,
	// without game data or allocating gigabytes of CARPATCH payloads.
	for _, p := range old.Patches {
		local(t, root, "mods/carswap/"+p.Out, "")
		if e := os.Truncate(filepath.Join(root, "mods", "carswap", p.Out), p.Bytes); e != nil {
			t.Fatal(e)
		}
		files = append(files, map[string]any{"name": p.Out, "sha": p.SHA, "saved": false})
	}
	raw, e := json.Marshal(map[string]any{"files": files})
	if e != nil {
		t.Fatal(e)
	}
	manifest := "mods/carswap/logos-sauvegarde/liste.json"
	local(t, root, manifest, string(raw))
	rows, _ := scan(root, nil)
	if len(rows) != 1 {
		t.Fatal(rows)
	}
	latest := realCarRelease(t, "v1.8")
	latest.Published = "2026-12-21"
	installed := realCarRelease(t, "v1.7")
	installed.Published = "2026-12-20"
	b := &checkBudget{repo: map[string][]Release{carSwapRepo: {latest, installed}}, errors: map[string]error{}, assets: map[string][]byte{}, icons: map[string][]byte{carSwapRepo: nil}}
	r := checkRow(context.Background(), root, rows[0], nil, Settings{Deep: true}, b)
	if r.Installed != "v1.7" || r.Latest != "v1.8" || !r.Update || !strings.Contains(r.Status, "UPDATE AVAILABLE") {
		t.Fatalf("%+v", r)
	}
	after, e := os.ReadFile(filepath.Join(root, manifest))
	if e != nil || !bytes.Equal(raw, after) {
		t.Fatal("manifest changed")
	}
	t.Logf("Official v1.7 installer-record fixture -> %s / %s: %s", r.Installed, r.Latest, r.Status)
	// A modified or missing patch must not be reported as a valid package.
	if e = os.Truncate(filepath.Join(root, "mods", "carswap", old.Patches[0].Out), 1); e != nil {
		t.Fatal(e)
	}
	updatedRows, _ := scan(root, nil)
	if len(updatedRows) != 1 || rows[0].Fingerprint == updatedRows[0].Fingerprint {
		t.Fatal("changed package sizes failed to invalidate cached update")
	}
	r = checkRow(context.Background(), root, updatedRows[0], nil, Settings{Deep: true}, b)
	if r.Installed != "Unknown" || r.Update {
		t.Fatal("modified package falsely matched", r)
	}
}
func TestLogoHeaderParsing(t *testing.T) {
	p := []patchSignature{{Out: "example.carpatch", Bytes: 12, SHA: strings.Repeat("a", 64)}}
	raw, _ := json.Marshal(map[string]any{"patches": p})
	var h [16]byte
	copy(h[:8], "LOGOPAK1")
	binary.LittleEndian.PutUint64(h[8:], uint64(len(raw)))
	got, e := readPackageSignatures(bytes.NewReader(append(h[:], raw...)))
	if e != nil || len(got) != 1 || got[0] != p[0] {
		t.Fatal(got, e)
	}
	binary.LittleEndian.PutUint64(h[8:], maxPackageHeader+1)
	if _, e = readPackageSignatures(bytes.NewReader(h[:])); e == nil {
		t.Fatal("huge header accepted")
	}
}
func TestRangeZIPReadsOnlyRelevantParts(t *testing.T) {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	// A realistic large ZIP with a tiny plugin and huge unrelated stored data.
	w, e := z.CreateHeader(&zip.FileHeader{Name: "mod/example.asi", Method: zip.Store})
	if e != nil {
		t.Fatal(e)
	}
	w.Write([]byte("mod binary"))
	w, e = z.CreateHeader(&zip.FileHeader{Name: "mod/data.bin", Method: zip.Store})
	if e != nil {
		t.Fatal(e)
	}
	w.Write(make([]byte, 12<<20))
	if e = z.Close(); e != nil {
		t.Fatal(e)
	}
	payload := buf.Bytes()
	budget := int64(3 << 20)
	downloaded := int64(0)
	rr := rangeZipReader{size: int64(len(payload)), remaining: maxRangePerArchive, shared: &budget, blocks: map[int64][]byte{}, fetch: func(off, count int64) ([]byte, error) {
		downloaded += count
		return append([]byte(nil), payload[off:off+count]...), nil
	}}
	zr, e := zip.NewReader(&rr, rr.size)
	if e != nil {
		t.Fatal(e)
	}
	matched, ok := binaryFromRange(zr, []string{"example.asi"}, hash([]byte("mod binary")))
	if !matched || !ok || downloaded >= 1<<20 {
		t.Fatal(matched, ok, downloaded)
	}
	t.Logf("Read %d bytes from %d-byte ZIP", downloaded, len(payload))
}
func TestCarSwapLiveRange(t *testing.T) {
	if os.Getenv("VITAL_CARSWAP_RANGE_LIVE") != "1" {
		t.Skip("optional network test")
	}
	r := realCarRelease(t, "v1.8")
	a := r.Assets[0]
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	b := &checkBudget{bytes: 4 << 20}
	z, e := b.remoteZip(ctx, a)
	if e != nil {
		t.Fatal(e)
	}
	f := zipNamedFile(z, "logos.pak")
	if f == nil {
		t.Fatal("missing package")
	}
	rd, e := f.Open()
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	ps, e := readPackageSignatures(rd)
	if e != nil {
		t.Fatal(e)
	}
	var all map[string]packageSignature
	json.Unmarshal(bundledCarSignatures, &all)
	want := all["v1.8"].Patches
	if len(ps) != len(want) {
		t.Fatal(len(ps), len(want))
	}
	for i := range ps {
		if ps[i] != want[i] {
			t.Fatal("different official manifest", ps[i], want[i])
		}
	}
	t.Logf("Live GitHub read only %d bytes of %d-byte archive", int64(4<<20)-b.bytes, a.Size)
}
