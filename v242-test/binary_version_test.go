package main

import (
	"context"
 "bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestBannerVersions(t *testing.T) {
	cases := []struct{ name, rel, repo, payload, want string }{
		{"vibrant RP", "plugins/VIbrant.asi", "properrrr/VIbrant", "\x00VIbrant 0.15.8-rp115-vise - Emergency Lighting Enhancement by Proper - 1.0.2.1\x00", "0.15.8-rp115"},
		{"vibrant stable", "plugins/VIbrant.asi", "properrrr/VIbrant", "\x00VIbrant 0.15.7-vise - Emergency Lighting Enhancement by Proper - 1.0.2.1\x00", "0.15.7"},
		{"generic named banner", "mods/fp_drivecam.dll", "", "\x00FP Drivecam version: v0.6.2\x00Unrelated lib v99.9.9\x00", "v0.6.2"},
		{"generic adjacent", "plugins/vi-stance.asi", "", "\x00vi-stance\x000.8.8-proper.4\x00TeamX\x00", "0.8.8-proper.4"},
		{"unrelated version", "plugins/VanIty.asi", "properrrr/VanIty", "\x00libxyz v98.7.6\x000.3.1\x00VanIty: initialized\x00", ""},
		{"not adjacent", "plugins/example.asi", "", "\x00example\x00Other dependency\x00v1.2.3\x00", ""},
		{"conflict", "plugins/example.asi", "", "\x00example v1.2.3\x00example v9.0.0\x00", ""},
		{"wrong identity", "plugins/VIbrant.asi", "properrrr/VIbrant", "\x00Other plugin 0.15.8-rp115\x00", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := bannerFromSections([][]byte{[]byte(c.payload)}, c.rel, c.repo)
			if got != c.want {
				t.Fatalf("got %q want %q", got, c.want)
			}
		})
	}
}
func TestWideBanner(t *testing.T) {
	s := utf16.Encode([]rune("Example version: v1.2.3\x00"))
	b := make([]byte, len(s)*2)
	for i, c := range s {
		binary.LittleEndian.PutUint16(b[i*2:], c)
	}
	if got := bannerFromSections([][]byte{b}, "plugins/example.asi", ""); got != "v1.2.3" {
		t.Fatal(got)
	}
}
func TestPrivateBuildStatus(t *testing.T) {
	for _, c := range []struct {
		installed, latest, want string
		trusted                 bool
	}{
		{"0.15.8-rp115", "0.15.7", "Test build ahead of release", true},
		{"0.15.8-rp115", "0.15.8", "Custom build / compare release", true},
		{"0.15.8-rp115", "0.15.9", "Custom build / compare release", true},
		{"0.8.8-proper.4", "v0.8.7-alpha.1", "Custom build / review repo", false},
		{"0.8.8-proper.4", "v0.8.8-proper.4", "Up to date", true},
	} {
		r := Row{Installed: c.installed, Latest: c.latest, Evidence: bannerEvidence}
		markStatus(&r, c.trusted)
		if r.Status != c.want || r.Update {
			t.Fatal(r, c)
		}
	}
}
func TestRealModBinaryFixtures(t *testing.T) {
	for _, c := range []struct{ env, rel, repo, ver string }{
		{"VITAL_VIBRANT_FIXTURE", "plugins/VIbrant.asi", "properrrr/VIbrant", "0.15.8-rp115"},
		{"VITAL_HOMESTEAD_041_FIXTURE","mods/homestead.dll","","0.4.1"},
 {"VITAL_HOMESTEAD_FIXTURE", "mods/homestead.dll", "", "0.2.0-rc.24"},
		{"VITAL_STANCE_FIXTURE", "plugins/vi-stance.asi", "", "0.8.8-proper.4"},
	} {
		t.Run(c.env, func(t *testing.T) {
			p := os.Getenv(c.env)
			if p == "" {
				t.Skip("optional real private binary fixture")
			}
			got := binaryBannerVersion(p, c.rel, c.repo)
			if got != c.ver {
				t.Fatalf("actual PE version got %q want %q", got, c.ver)
			}
			v, e := os.ReadFile(p)
			if e != nil {
				t.Fatal(e)
			}
			root := t.TempDir()
			local(t, root, c.rel, string(v))
			rows, _ := scan(root, nil)
			if len(rows) != 1 || rows[0].Installed != c.ver || rows[0].Evidence != bannerEvidence {
				t.Fatalf("%+v", rows)
			}
			if c.repo != "" {
				b := &checkBudget{repo: map[string][]Release{strings.ToLower(c.repo): {{Tag: "0.15.7", Published: "2026-12-19"}}}, errors: map[string]error{}, assets: map[string][]byte{}, icons: map[string][]byte{strings.ToLower(c.repo): nil}}
				r := checkRow(context.Background(), root, rows[0], nil, Settings{Deep: true}, b)
				if r.Installed != c.ver || r.Latest != "0.15.7" || r.Status != "Test build ahead of release" || r.Update {
					t.Fatal(r)
				}
				after, e := os.ReadFile(filepath.Join(root, c.rel))
				if e != nil || hash(v) != hash(after) {
					t.Fatal("read-only check changed original")
				}
				t.Logf("%s detected as %s against release %s: %s", r.Name, r.Installed, r.Latest, r.Status)
			}
		})
	}
}

func TestRustLengthPrefixedBanners(t *testing.T) {
	format := func(first, second string) []byte {
		out := []byte{byte(len(first))}
		out = append(out, []byte(first)...)
		out = append(out, 0xc0, byte(len(second)))
		return append(out, []byte(second)...)
	}
	for _, c := range []struct{ first, second, want string }{
		{"homestead 0.2.0-rc.24 (", ") loaded into process ", "0.2.0-rc.24"},
		{"homestead 0.2.0-rc.25 (", ") loaded into process ", "0.2.0-rc.25"},
		{"homestead 9.0.0 (", ") available for update ", ""},
		{"anothermod 9.0.0 (", ") loaded into process ", ""},
		{"update homestead 9.0.0 (", ") loaded into process ", ""},
		{"homestead 1.2.3 invalid", ") loaded into process ", ""},
	} {
		if got := bannerFromSections([][]byte{format(c.first, c.second)}, "mods/homestead.dll", ""); got != c.want {
			t.Fatalf("%q got %q want %q", c.first, got, c.want)
		}
	}
	malformed := format("homestead 0.2.0-rc.24 (", ") loaded into process ")
	malformed[0]++
	if got := bannerFromSections([][]byte{malformed}, "mods/homestead.dll", ""); got != "" {
		t.Fatal(got)
	}
	conflict := append(format("homestead 0.2.0-rc.24 (", ") loaded into process "), format("homestead 0.2.0-rc.25 (", ") loaded into process ")...)
	if got := bannerFromSections([][]byte{conflict}, "mods/homestead.dll", ""); got != "" {
		t.Fatal(got)
	}
	if got := bannerFromSections([][]byte{format("ExampleMod 1.4.2 (", ") started ")}, "plugins/ExampleMod.asi", ""); got != "1.4.2" {
		t.Fatal(got)
	}
}

func TestLargeBannerWindows(t *testing.T){
 data:=make([]byte,10<<20)
 record:=[]byte("\x11homestead 0.4.1 (\xc0\x16) loaded into process \xc0\x00")
 copy(data[5215640:],record)
 check:=func(name string)string{return detectBanner(func(yield func(bannerBlock)bool){
 if !streamBanner(bytes.NewReader(data),len(data),yield){t.Fatal("stream error")}
 },name,"")}
 if got:=check("mods/homestead.dll");got!="0.4.1"{t.Fatal(got)}
 copy(data[9*bannerChunk-6:],[]byte("ExampleMod 1.4.3\x00"))
 if got:=check("plugins/ExampleMod.asi");got!="1.4.3"{t.Fatal(got)}
 copy(data[9*bannerChunk+100:],[]byte("homestead 0.5.1\x00"))
 if got:=check("mods/homestead.dll");got!=""{t.Fatal("conflicting versions",got)}
 if streamBanner(bytes.NewReader(data[:1]),100,func(bannerBlock)bool{return true}){t.Fatal("truncated section")}
}
