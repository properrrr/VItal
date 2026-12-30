package main

import (
	"encoding/json"
	"os"
	"testing"
)

func TestHistory(t *testing.T) {
	b, e := os.ReadFile("../../" + file)
	if e != nil {
		t.Fatal(e)
	}
	d, h, e := decodeFaster(b)
	if e != nil || len(h) < 2 || h[0].Build != 214 || h[1].Build != 215 {
		t.Fatal(e)
	}
	first := d.Releases[0]
	last := d.Releases[len(h)-1]
	short, _ := json.Marshal(fasterDocument{1, []signedFaster{first}})
	added, e := collect(short, d.Releases[1])
	if e != nil {
		t.Fatal(e)
	}
	_, got, e := decodeFaster(added)
	if e != nil || len(got) != 2 || got[0] != h[0] || got[1] != h[1] {
		t.Fatal("append failed")
	}
	if v, e := collect(b, last); v != nil || e != nil {
		t.Fatal("duplicate changed registry")
	}
	for _, bad := range []signedFaster{first, {last.Manifest + " ", last.Signature}, {last.Manifest, first.Signature}, {last.Manifest, ""}} {
		if v, e := collect(b, bad); e == nil || v != nil {
			t.Fatal("unsafe append")
		}
	}
	if _, e := collect([]byte("{}"), last); e == nil {
		t.Fatal("invalid history accepted")
	}
}
