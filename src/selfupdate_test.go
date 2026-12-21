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

func TestCleanUpdateBackups(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "VItal-v2.2.5.exe")
	updates := filepath.Join(root, "updates")
	writeFile := func(path, contents string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(target, "new")
	for _, tc := range []struct {
		name, backup, helper, ready string
		failed                      bool
		remove                      bool
	}{
		{"apply-100", "old", "old", "ready", false, true},
		{"apply-101", "old", "unknown", "ready", false, false},
		{"apply-102", "new", "new", "ready", false, false},
		{"apply-103", "old", "old", "ready", true, false},
		{"apply-104", "old", "old", "", false, false},
		{"apply-invalid", "old", "old", "ready", false, false},
		{"apply-105", "old", "", "ready", false, false},
	} {
		dir := filepath.Join(updates, tc.name)
		b := target + ".previous-" + tc.name + ".exe"
		writeFile(b, tc.backup)
		if tc.helper != "" {
			writeFile(filepath.Join(dir, "helper.exe"), tc.helper)
		}
		if tc.ready != "" {
			writeFile(filepath.Join(dir, "ready"), tc.ready)
		}
		if tc.failed {
			writeFile(filepath.Join(dir, "error.txt"), "failed")
		}
		cleanUpdateBackups(target, updates)
		_, err := os.Stat(b)
		if tc.remove != os.IsNotExist(err) {
			t.Fatalf("%s: %v", tc.name, err)
		}
	}
	unrelated := filepath.Join(root, "VItal-v2.2.4.exe")
	writeFile(unrelated, "old")
	cleanUpdateBackups(target, updates)
	if got, err := os.ReadFile(unrelated); err != nil || string(got) != "old" {
		t.Fatal("unrelated file affected", err)
	}
	if got, err := os.ReadFile(target); err != nil || string(got) != "new" {
		t.Fatal("running file affected", err)
	}
}

func TestVersionedAppReplacement(t *testing.T) {
	for _, mode := range []string{"success", "collision", "launch failed"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			target := filepath.Join(dir, "VItal-v2.2.5.exe")
			destination := latestAppPath(target, "v2.2.8")
			if filepath.Base(destination) != "VItal-v2.2.8.exe" {
				t.Fatal(destination)
			}
			stage := filepath.Join(dir, "stage.exe")
			helperDir := filepath.Join(dir, "updates", "apply-123")
			backup := target + ".previous-apply-123.exe"
			put := func(path, content string) {
				t.Helper()
				if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
					t.Fatal(e)
				}
				if e := os.WriteFile(path, []byte(content), 0600); e != nil {
					t.Fatal(e)
				}
			}
			put(target, "old")
			put(stage, "new")
			put(filepath.Join(helperDir, "helper.exe"), "old")
			put(filepath.Join(helperDir, "ready"), "ready")
			if e := save(filepath.Join(helperDir, "paths.json"), updatePaths{Target: target, Destination: destination}); e != nil {
				t.Fatal(e)
			}
			if mode == "collision" {
				put(destination, "existing")
			}
			e := replaceAndLaunchTo(target, stage, backup, destination, func(path string) error {
				if path != destination {
					t.Fatal(path)
				}
				if mode == "launch failed" {
					return errors.New("failed")
				}
				return nil
			})
			if mode == "success" {
				if e != nil {
					t.Fatal(e)
				}
				if _, e := os.Stat(target); !os.IsNotExist(e) {
					t.Fatal("old filename still present", e)
				}
				cleanUpdateBackups(destination, filepath.Join(dir, "updates"))
				if _, e := os.Stat(backup); !os.IsNotExist(e) {
					t.Fatal("backup remains", e)
				}
				if b, e := os.ReadFile(destination); e != nil || string(b) != "new" {
					t.Fatal("new file missing", e)
				}
			} else {
				if e == nil {
					t.Fatal("unexpected success")
				}
				if b, e := os.ReadFile(target); e != nil || string(b) != "old" {
					t.Fatal("old version not restored", e)
				}
				if mode == "collision" {
					if b, e := os.ReadFile(destination); e != nil || string(b) != "existing" {
						t.Fatal("existing destination changed", e)
					}
				}
			}
		})
	}
	if got := latestAppPath("MyVItal.exe", "v2.2.8"); got != "MyVItal.exe" {
		t.Fatal(got)
	}
}
