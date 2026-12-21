package main

import (
	"image"
	"image/color"
	"os"
	"strings"
	"testing"
)

func TestVanityProjectArtwork(t *testing.T) {
	readme := []byte(`<img src="VanIty-Logo.png" width="420" alt="VanIty by Proper — three Leonida license plates">
 ![avatar](proper-profile.png)
 ![badge](https://img.shields.io/badge/foo.png)
 ![logo](https://raw.githubusercontent.com/someone/other/main/logo.png)`)
	c := readmeArt("properrrr/VanIty", "main", readme)
	if len(c) != 1 || c[0].Path != "VanIty-Logo.png" {
		t.Fatal(c)
	}
	ranked := rankArt("properrrr/VanIty", []artTreeItem{
		{"proper-logo.png", "blob", 1000}, {"other/avatar.png", "blob", 1000}, {"VanIty-Logo.png", "blob", 2872226}, {"logo.png", "blob", 2000},
	})
	if len(ranked) != 2 || ranked[0].Path != "VanIty-Logo.png" {
		t.Fatal(ranked)
	}
	if len(artPixels(bundledVanityArt)) != modArtSize*modArtSize*4 {
		t.Fatal("bundled VanIty art invalid")
	}
	if p := os.Getenv("VITAL_VANITY_ART_FIXTURE"); p != "" {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		if len(b) <= 2<<20 || len(artPixels(b)) != modArtSize*modArtSize*4 {
			t.Fatal("large real project logo was not decoded")
		}
		t.Logf("Actual VanIty logo: %d bytes; rendered at %dx%d", len(b), modArtSize, modArtSize)
	}
	if !strings.Contains(rawRepoImage("properrrr/VanIty", "main", "VanIty-Logo.png"), "/VanIty-Logo.png") {
		t.Fatal("official icon link")
	}
}
func TestAreaResampling(t *testing.T) {
	im := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	im.SetNRGBA(0, 0, color.NRGBA{255, 255, 255, 255})
	im.SetNRGBA(1, 0, color.NRGBA{0, 0, 0, 255})
	im.SetNRGBA(0, 1, color.NRGBA{0, 0, 0, 255})
	im.SetNRGBA(1, 1, color.NRGBA{255, 255, 255, 255})
	b := areaRGBA(im, 1, 1, color.NRGBA{0, 0, 0, 255})
	if b[0] != 128 || b[1] != 128 || b[2] != 128 || b[3] != 255 {
		t.Fatal(b)
	}
	if len(resizedModArtwork(nil, 40)) != 40*40*4 {
		t.Fatal("wrong thumbnail dimensions")
	}
}
