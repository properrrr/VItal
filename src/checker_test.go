package main

import (
	"archive/zip"
	"bytes"
	"context"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func local(t *testing.T, root, rel, content string) {
	t.Helper()
	f := filepath.Join(root, filepath.FromSlash(rel))
	if e := os.MkdirAll(filepath.Dir(f), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(f, []byte(content), 0600); e != nil {
		t.Fatal(e)
	}
}
func TestScanAllFolders(t *testing.T) {
	p := t.TempDir()
	for _, rel := range []string{"vodka.exe", "mods/Achievements.dll", "plugins/VanIty.asi", "plugins/vise-menu.asi", "vise_core.dll", "xinput1_4.dll", "mods/sub/helper.dll", "scripts/disabled/old.lua", "scripts/lib/util.luau", "bin/plugins/nested.asi"} {
		local(t, p, rel, "fixture")
	}
	local(t, p, "scripts/MyMod.luau", "-- @version v1.2.3\n-- @repo https://github.com/example/MyMod\nprint('hello')")
	rows, err := scan(p, nil)
	if err != "" {
		t.Fatal(err)
	}
	m := map[string]Row{}
	for _, r := range rows {
		m[r.Rel] = r
	}
	if len(rows) != 10 {
		t.Fatal(rows)
	}
	if m["plugins/VanIty.asi"].Repo != "properrrr/VanIty" || !m["plugins/VanIty.asi"].Confirmed {
		t.Fatal(m)
	}
	if m["scripts/MyMod.luau"].Installed != "v1.2.3" || m["scripts/MyMod.luau"].Repo != "example/MyMod" {
		t.Fatal(m)
	}
	if m["plugins/vise-menu.asi"].Kind != "dependency" || m["vise_core.dll"].Kind != "dependency" || m["scripts/disabled/old.lua"].Kind != "other" || m["mods/sub/helper.dll"].Kind != "other" || m["scripts/lib/util.luau"].Kind != "other" {
		t.Fatal(m)
	}
	if m["bin/plugins/nested.asi"].Kind != "mod" {
		t.Fatal(m)
	}
}
func TestManualMappingAndFolder(t *testing.T) {
	p := t.TempDir()
	local(t, p, "vodka.exe", "x")
	local(t, p, "plugins/sub/Example.dll", "x")
	root, e := runnerRoot(filepath.Join(p, "plugins"))
	if e != nil || root != p {
		t.Fatal(root, e)
	}
	rows, _ := scan(p, map[string]string{strings.ToLower(p) + "|plugins/sub/example.dll": "owner/Repo"})
	if len(rows) != 1 || rows[0].Repo != "owner/Repo" || rows[0].Kind != "mod" {
		t.Fatal(rows)
	}
}
func TestSymlinksNotFollowed(t *testing.T) {
	p := t.TempDir()
	q := t.TempDir()
	local(t, q, "test.lua", "-- @version 1.0.0")
	if e := os.Mkdir(filepath.Join(p, "scripts"), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(filepath.Join(q, "test.lua"), filepath.Join(p, "scripts", "linked.lua")); e != nil {
		t.Skip(e)
	}
	rows, _ := scan(p, nil)
	if len(rows) != 0 {
		t.Fatal(rows)
	}
}
func TestVersionCompare(t *testing.T) {
	for _, v := range []struct {
		a, b string
		cmp  int
		ok   bool
	}{{"v1.9.0", "v1.10.0", -1, true}, {"1.2", "v1.2.0.0", 0, true}, {"1.1.0-beta.2", "1.1.0-beta.10", -1, true}, {"1.1.0-rc.1", "1.1.0", -1, true}, {"v0.8.8-proper.3", "v0.8.8-proper.4", -1, true}, {"v0.8.8-proper.4", "v0.8.8", 0, false}, {"bad", "1.2", 0, false}} {
		c, ok := compareVersion(v.a, v.b)
		if c != v.cmp || ok != v.ok {
			t.Fatal(v, c, ok)
		}
	}
}
func TestStatuses(t *testing.T) {
	for _, v := range []struct {
		installed, latest, want string
		trusted, update         bool
	}{
		{"v1.0", "v2.0", "UPDATE AVAILABLE", true, true}, {"v1.0", "v2.0", "Possible update", false, false}, {"1.0.0.0", "v1.0", "Up to date", true, false}, {"v2.0", "v1.0", "Newer than listed release", true, false}, {"Unknown", "v2.0", "Version unknown", true, false}, {"custom", "v1.0", "Compare releases", true, false}} {
		r := Row{Installed: v.installed, Latest: v.latest}
		markStatus(&r, v.trusted)
		if !strings.Contains(r.Status, v.want) || r.Update != v.update {
			t.Fatal(r, v)
		}
	}
}
func TestLatestPolicy(t *testing.T) {
	rs := []Release{{Tag: "v3", Draft: true, Published: "2026-12-22"}, {Tag: "v2-beta", Prerelease: true, Published: "2026-12-21"}, {Tag: "v1", Published: "2026-12-20"}}
	if r, ok := chooseLatest(rs, false); !ok || r.Tag != "v1" {
		t.Fatal(r)
	}
	if r, ok := chooseLatest(rs, true); !ok || r.Tag != "v2-beta" {
		t.Fatal(r)
	}
	if r, ok := chooseLatest(rs[:2], false); !ok || r.Tag != "v2-beta" {
		t.Fatal(r)
	}
}
func zipFixture(t *testing.T, name, contents string) []byte {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	w, e := z.Create(name)
	if e != nil {
		t.Fatal(e)
	}
	w.Write([]byte(contents))
	if e = z.Close(); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}
func TestScriptAndBinaryHashes(t *testing.T) {
	payload := "-- version: 1.2.3"
	r := Row{Rel: "scripts/test.luau", LocalHash: hash([]byte(payload)), Latest: "v2.0"}
	z := zipFixture(t, "scripts/test.luau", payload)
	b := checkBudget{bytes: 1 << 20, assets: map[string][]byte{"fixture": z}}
	rs := []Release{{Tag: "v2.0", Assets: []Asset{{Name: "test.luau", Digest: "sha256:" + hash([]byte("different"))}}}, {Tag: "v1.2.3", Assets: []Asset{{Name: "test.zip", URL: "fixture", Size: int64(len(z))}}}}
	tag, ok := b.match(context.Background(), r, rs, true)
	if !ok || tag != "v1.2.3" {
		t.Fatal(tag, ok)
	}
	rs[0].Assets[0].Digest = "sha256:" + r.LocalHash
	tag, ok = b.match(context.Background(), r, rs, false)
	if !ok || tag != "v2.0" {
		t.Fatal(tag, ok)
	}
}
func TestScriptMetadataConflicts(t *testing.T) {
	p := t.TempDir()
	local(t, p, "test.lua", "-- @version 1.2.3\nlocal VERSION = \"2.0.0\"")
	v, _ := scriptMetadata(filepath.Join(p, "test.lua"))
	if v != "" {
		t.Fatal(v)
	}
}
func TestRepositoryLink(t *testing.T) {
	if s := releasePage("properrrr/VanIty", "v0.3.1"); s != "https://github.com/properrrr/VanIty/releases/tag/v0.3.1" {
		t.Fatal(s)
	}
	if s := releasePage("evil.com/a/b", "v1"); s != "" {
		t.Fatal(s)
	}
}
func TestCatalogFixture(t *testing.T) {
	f := os.Getenv("VITAL_CATALOG_FIXTURE")
	if f == "" {
		t.Skip("optional fixture")
	}
	b, e := os.ReadFile(f)
	if e != nil {
		t.Fatal(e)
	}
	entries := parseCatalog(b)
	if len(entries) < 100 {
		t.Fatal(len(entries))
	}
	t.Logf("Parsed %d public repository links", len(entries))
}
func TestReadOnlyCheckWithFixtures(t *testing.T) {
	root := t.TempDir()
	local(t, root, "plugins/VanIty.asi", "old binary")
	before, _ := os.ReadFile(filepath.Join(root, "plugins", "VanIty.asi"))
	rows, _ := scan(root, nil)
	r := rows[0]
	b := &checkBudget{repo: map[string][]Release{"properrrr/vanity": {{Tag: "v0.4.0", Published: "2026-12-20", Assets: []Asset{{Name: "VanIty.asi", Digest: "sha256:" + hash([]byte("new binary"))}}}, {Tag: "v0.3.1", Published: "2026-12-19", Assets: []Asset{{Name: "VanIty.asi", Digest: "sha256:" + hash(before)}}}}}, errors: map[string]error{}, assets: map[string][]byte{}, icons: map[string][]byte{"properrrr/vanity": nil}}
	r = checkRow(context.Background(), root, r, nil, Settings{}, b)
	if !r.Update || r.Installed != "v0.3.1" || r.Latest != "v0.4.0" || r.Link != "https://github.com/properrrr/VanIty/releases/tag/v0.4.0" {
		t.Fatal(r)
	}
	after, _ := os.ReadFile(filepath.Join(root, "plugins", "VanIty.asi"))
	if !bytes.Equal(before, after) {
		t.Fatal("local mod changed")
	}
}

func TestClearVersionStatuses(t *testing.T) {
	for _, tc := range []struct{ installed, latest, evidence, want string }{
		{"0.14.2.0", "v0.14.2-alpha", "Local file metadata", "Same version / channel unclear"},
		{"v0.3.4-rc.1", "v0.3.3", "Release binary SHA-256 match", "Preview ahead of stable"},
		{"0.16.0.0", "v0.15.8", "Local file metadata", "Local version higher / verify"},
	} {
		r := Row{Installed: tc.installed, Latest: tc.latest, Evidence: tc.evidence}
		markStatus(&r, true)
		if r.Status != tc.want || r.Update {
			t.Fatalf("%+v", r)
		}
	}
}
func TestCarswapAndHelperClassification(t *testing.T) {
	root := t.TempDir()
	for _, rel := range []string{"mods/carswap.dll", "plugins/.disabled/hello.asi", "mods/vi-stance/ui/vi_stance.luau", "plugins/vi-stance.asi", "scripts/vi_stance.luau"} {
		local(t, root, rel, "fixture")
	}
	rows, _ := scan(root, nil)
	m := map[string]Row{}
	for _, r := range rows {
		m[r.Rel] = r
	}
	r := m["mods/carswap.dll"]
	if r.Repo != "robin00795/gta6-real-car-logos" || !r.Confirmed || r.Name != "Real Car Logos (Carswap)" {
		t.Fatal(r)
	}
	if m["plugins/.disabled/hello.asi"].Kind != "other" || m["mods/vi-stance/ui/vi_stance.luau"].Kind != "other" {
		t.Fatal(m)
	}
	if m["plugins/vi-stance.asi"].Kind != "mod" || m["scripts/vi_stance.luau"].Kind != "mod" {
		t.Fatal(m)
	}
}
func TestOnlyGitHubRepositories(t *testing.T) {
	for _, raw := range []string{
		"https://untrusted.example/a/b/releases/tag/v1.0",
		"https://github.com.evil.test/a/b",
		"https://github.com@evil.test/a/b",
		"http://github.com/a/b",
	} {
		u, _ := url.Parse(raw)
		if permitted(u) || repoFromSourceLink(raw) != "" {
			t.Fatal("unsupported URL accepted", raw)
		}
		req, err := http.NewRequest("GET", raw, nil)
		if err != nil || client.CheckRedirect(req, nil) == nil {
			t.Fatal("unsupported redirect accepted", raw)
		}
	}
	legacy := "gtahub:seven/homestead"
	if validRepo(legacy) || repositoryURL(legacy) != "" || apiRepo(legacy) != "" || releasePage(legacy, "v1.0") != "" {
		t.Fatal("legacy provider accepted")
	}
	if githubCacheResult(Row{Repo: legacy}) || githubCacheResult(Row{Candidates: []string{legacy}}) ||
		githubCacheResult(Row{Repo: "properrrr/VanIty", Link: "https://untrusted.example/release"}) {
		t.Fatal("legacy cached URL accepted")
	}
	if !githubCacheResult(Row{Repo: "properrrr/VanIty", Latest: "v0.3.1", Link: "https://github.com/properrrr/VanIty/releases/tag/v0.3.1"}) {
		t.Fatal("valid GitHub cached row rejected")
	}
	root := t.TempDir()
	local(t, root, "mods/Homestead.dll", "old binary")
	rows, _ := scan(root, map[string]string{"mods/homestead.dll": legacy})
	if len(rows) != 1 || rows[0].Repo != "" || rows[0].Confirmed {
		t.Fatal("legacy mapping imported", rows)
	}
	entries := githubCatalogEntries([]CatalogEntry{{Repo: legacy, Slug: "homestead"}, {Repo: "owner/homestead", Slug: "homestead"}})
	if len(entries) != 1 || entries[0].Repo != "owner/homestead" {
		t.Fatal("legacy catalog entries retained", entries)
	}
}
