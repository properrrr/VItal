package main

import (
	"context"
	"os"
	"strings"
	"testing"
)

const directoryFixture = `{"schema":1,"mods":[
{"id":"homestead","name":"Homestead","kind":"mod","homepage":"https://unsupported.example/seven/homestead","versions":[
{"version":"0.2.0-rc.21","install":[{"from":"homestead.dll","to":"{mods}/"}],"asset":{"url":"https://untrusted.example/file.zip"}},
{"version":"0.2.0-rc.25","install":[{"from":"homestead.dll","to":"{mods}/"}]},
{"version":"0.2.0-rc.19","install":[{"from":"homestead.dll","to":"{mods}/"}]}]},
{"id":"another-tool","name":"Another Tool","kind":"mod","homepage":"https://github.com/test/tool","versions":[
{"version":"1.9","install":[{"from":"build/AnotherTool.asi","to":"{mods}/"}]},
{"version":"1.10","install":[{"from":"build/AnotherTool.asi","to":"{mods}/"}]},
{"version":"2.0-beta","install":[{"from":"build/AnotherTool.asi","to":"{mods}/"}]}]},
{"id":"framework","kind":"framework","versions":[{"version":"2.0","install":[{"from":"homestead.dll","to":"{mods}/"}]}]}
]}`

func TestDirectoryFallback(t *testing.T) {
	entries := parseDirectory([]byte(directoryFixture))
	if len(entries) != 2 || entries[0].Homepage != "" || entries[1].Homepage != "test/tool" {
		t.Fatal(entries)
	}
	root := t.TempDir()
	r := Row{Rel: "mods/homestead.dll", Kind: "mod", Installed: "0.2.0-rc.21", Evidence: bannerEvidence}
	if !applyDirectory(root, &r, entries, Settings{IncludePre: true}) || r.Latest != "0.2.0-rc.25" || !r.Update || !safeCacheResult(r) {
		t.Fatal(r)
	}
	if r.Link != "https://aviary.at/mods/homestead/" || strings.Contains(r.Evidence, "untrusted") {
		t.Fatal(r)
	}
	r = Row{Rel: "bin/mods/homestead.dll", Kind: "mod", Installed: "Unknown"}
	if !applyDirectory(root, &r, entries, Settings{IncludePre: true}) || r.Update || r.Status != "Version unknown / directory" {
		t.Fatal(r)
	}
	r = Row{Rel: "mods/homestead.dll", Kind: "mod", Installed: "0.2.0-rc.21"}
	if !applyDirectory(root, &r, entries, Settings{}) || r.Update || r.Status != "Preview only / enable prereleases" {
		t.Fatal(r)
	}
	r = Row{Rel: "mods/homestead.dll", Kind: "mod", Installed: "0.2.0.0", Evidence: "Local file metadata"}
	if !applyDirectory(root, &r, entries, Settings{IncludePre: true}) || r.Update || r.Status != "Same version / channel unclear" {
		t.Fatal(r)
	}
	r = Row{Rel: "plugins/AnotherTool.asi", Kind: "mod", Installed: "1.9"}
	if !applyDirectory(root, &r, entries, Settings{}) || !r.Update || r.Latest != "1.10" {
		t.Fatal(r)
	}
	r.Link = "https://untrusted.example/file.zip"
	if safeCacheResult(r) {
		t.Fatal("unsafe link accepted")
	}
}

func TestDirectoryAmbiguity(t *testing.T) {
	entries := parseDirectory([]byte(directoryFixture))
	duplicate := entries[0]
	duplicate.ID = "other-homestead"
	entries = append(entries, duplicate)
	r := Row{Rel: "mods/homestead.dll", Kind: "mod", Installed: "0.2.0-rc.21"}
	if applyDirectory(t.TempDir(), &r, entries, Settings{IncludePre: true}) {
		t.Fatal("ambiguous match accepted")
	}
	r.Repo = "someone/else"
	if applyDirectory(t.TempDir(), &r, entries[:2], Settings{IncludePre: true}) {
		t.Fatal("wrong repository accepted")
	}
	r.Repo = ""
	r.Kind = "dependency"
	if applyDirectory(t.TempDir(), &r, entries[:2], Settings{IncludePre: true}) {
		t.Fatal("dependency checked")
	}
	for _, v := range []directoryInstall{{"*.dll", "{mods}/"}, {"../foo.dll", "{mods}/"}, {"foo.dll", "{mods}/../"}, {"foo.dll", "https://other.example/"}} {
		if directoryFile(v) != "" {
			t.Fatal(v)
		}
	}
}

func TestDirectoryLiveMetadataFixture(t *testing.T) {
	f := os.Getenv("VITAL_DIRECTORY_FIXTURE")
	if f == "" {
		t.Skip("optional captured metadata fixture")
	}
	raw, e := os.ReadFile(f)
	if e != nil {
		t.Fatal(e)
	}
	entries := parseDirectory(raw)
	r := Row{Rel: "mods/homestead.dll", Kind: "mod", Installed: "0.2.0-rc.21", Evidence: bannerEvidence}
	if !applyDirectory(t.TempDir(), &r, entries, Settings{IncludePre: true}) || r.Latest != "0.2.0-rc.25" || !r.Update {
		t.Fatal(r)
	}
}

func TestGitHubReleasePreferredOverDirectory(t *testing.T) {
	entries := parseDirectory([]byte(directoryFixture))
	r := Row{Rel: "mods/AnotherTool.asi", Kind: "mod", Repo: "test/tool", Confirmed: true, Installed: "1.0"}
	b := &checkBudget{repo: map[string][]Release{"test/tool": {{Tag: "v1.11"}}}, errors: map[string]error{}, icons: map[string][]byte{"test/tool": nil}, directoryLoaded: true, directoryEntries: entries}
	got := checkRow(context.Background(), t.TempDir(), r, nil, Settings{}, b)
	if got.Latest != "v1.11" || got.DirectoryID != "" || !got.Update {
		t.Fatal(got)
	}
}

func TestRealHomesteadDirectoryUpdate(t *testing.T) {
	p := os.Getenv("VITAL_HOMESTEAD_FIXTURE")
	if p == "" {
		t.Skip("optional local binary fixture")
	}
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	root := t.TempDir()
	local(t, root, "mods/homestead.dll", string(b))
	rows, _ := scan(root, nil)
	if len(rows) != 1 || rows[0].Installed != "0.2.0-rc.24" {
		t.Fatal(rows)
	}
	budget := &checkBudget{directoryLoaded: true, directoryEntries: parseDirectory([]byte(directoryFixture))}
	r := checkRow(context.Background(), root, rows[0], nil, Settings{IncludePre: true}, budget)
	if r.Latest != "0.2.0-rc.25" || !r.Update || r.Installed != "0.2.0-rc.24" || r.DirectoryID != "homestead" {
		t.Fatal(r)
	}
	t.Logf("installed=%s latest=%s status=%s", r.Installed, r.Latest, r.Status)
}
