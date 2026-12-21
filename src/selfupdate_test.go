package main

import (
	"bytes"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func officialFixture(tag string) Asset {
	n := "VItal-" + tag + ".exe"
	return Asset{Name: n, URL: "https://github.com/" + appUpdateRepo + "/releases/download/" + tag + "/" + n, Size: 100, Digest: "sha256:" + strings.Repeat("ab", 32)}
}
func TestAppUpdateOffer(t *testing.T) {
	releases := []Release{
		{Tag: "v8.0.0", Draft: true, Assets: []Asset{officialFixture("v8.0.0")}},
		{Tag: "v7.0.0", Prerelease: true, Assets: []Asset{officialFixture("v7.0.0")}},
		{Tag: "v6.0.0-beta", Assets: []Asset{officialFixture("v6.0.0-beta")}},
		{Tag: "v2.9.0", Assets: []Asset{officialFixture("v2.9.0")}},
		{Tag: "v2.10.0", Assets: []Asset{officialFixture("v2.10.0")}},
	}
	o := appOffer(releases, "2.2.0")
	if o == nil || o.Tag != "v2.10.0" || !o.automatic() || o.Page != "https://github.com/"+appUpdateRepo+"/releases/tag/v2.10.0" {
		t.Fatal(o)
	}
	if appOffer(releases, "2.10.0") != nil {
		t.Fatal("same or older release offered")
	}
}
func TestAppUpdaterRejectsOtherSources(t *testing.T) {
	for _, raw := range []string{
		"https://untrusted.example/properrrr/VItal/releases/download/v3.0.0/VItal-v3.0.0.exe",
		"https://github.com/other/VItal/releases/download/v3.0.0/VItal-v3.0.0.exe",
		"https://github.com.evil.example/properrrr/VItal/releases/download/v3.0.0/VItal-v3.0.0.exe",
		"https://github.com@evil.example/properrrr/VItal/releases/download/v3.0.0/VItal-v3.0.0.exe",
		"http://github.com/properrrr/VItal/releases/download/v3.0.0/VItal-v3.0.0.exe",
	} {
		a := officialFixture("v3.0.0")
		a.URL = raw
		o := appOffer([]Release{{Tag: "v3.0.0", Assets: []Asset{a}}}, "2.2.0")
		if o == nil || o.automatic() {
			t.Fatal(raw, o)
		}
	}
	u, _ := url.Parse("https://untrusted.example/some/repo")
	if officialAppHost(u) {
		t.Fatal("Non-GitHub hosts must not supply app updates")
	}
}
func TestAppChecksumPolicy(t *testing.T) {
	a := officialFixture("v3.0.0")
	a.Digest = ""
	o := appOffer([]Release{{Tag: "v3.0.0", Assets: []Asset{a}}}, "2.2.0")
	if o.automatic() {
		t.Fatal("automatic update without checksum")
	}
	c := a
	c.Name += ".sha256"
	c.URL += ".sha256"
	c.Size = 100
	o = appOffer([]Release{{Tag: "v3.0.0", Assets: []Asset{a, c}}}, "2.2.0")
	if !o.automatic() {
		t.Fatal("valid companion checksum ignored")
	}
	expected := strings.Repeat("3a", 32)
	if checksumContents([]byte(expected+"  "+a.Name+"\n"), a.Name) != expected {
		t.Fatal("checksum parsing failed")
	}
	if checksumContents([]byte(expected+" wrong.exe"), a.Name) != "" {
		t.Fatal("wrong filename accepted")
	}
	if verifyAppDownload([]byte("bad"), 3, hash([]byte("bad"))) == nil {
		t.Fatal("non-PE accepted")
	}
	if verifyAppDownload([]byte("bad"), 3, expected) == nil {
		t.Fatal("wrong SHA accepted")
	}
}
func TestAppExecutableVerification(t *testing.T) {
	f := os.Getenv("VITAL_APP_PE_FIXTURE")
	if f == "" {
		t.Skip("optional Windows PE fixture")
	}
	b, e := os.ReadFile(f)
	if e != nil {
		t.Fatal(e)
	}
	if e = verifyAppDownload(b, int64(len(b)), hash(b)); e != nil {
		t.Fatal(e)
	}
	b[0] ^= 1
	if verifyAppDownload(b, int64(len(b)), strings.Repeat("1", 64)) == nil {
		t.Fatal("modified payload accepted")
	}
}
func TestAppReplacementAndRollback(t *testing.T) {
	for _, mode := range []string{"success", "launch failed", "missing stage"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			target := filepath.Join(dir, "VItal.exe")
			stage := filepath.Join(dir, "next.exe")
			backup := filepath.Join(dir, "previous.exe")
			if e := os.WriteFile(target, []byte("old"), 0600); e != nil {
				t.Fatal(e)
			}
			if mode != "missing stage" {
				if e := os.WriteFile(stage, []byte("new"), 0600); e != nil {
					t.Fatal(e)
				}
			}
			calls := 0
			e := replaceAndLaunch(target, stage, backup, func(p string) error {
				calls++
				b, e := os.ReadFile(p)
				if e != nil || !bytes.Equal(b, []byte("new")) {
					t.Fatal("new file not installed")
				}
				if mode == "launch failed" {
					return errors.New("launch failed")
				}
				return nil
			})
			got, readErr := os.ReadFile(target)
			if readErr != nil {
				t.Fatal(readErr)
			}
			if mode == "success" {
				if e != nil || string(got) != "new" || calls != 1 {
					t.Fatal(e, string(got), calls)
				}
				before, _ := os.ReadFile(backup)
				if string(before) != "old" {
					t.Fatal("previous version not retained")
				}
			} else if e == nil || string(got) != "old" {
				t.Fatal(e, string(got))
			}
		})
	}
}
