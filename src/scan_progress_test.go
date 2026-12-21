package main

import (
	"testing"
	"time"
)

func TestScanProgress(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		p           ScanProgress
		fraction    float64
		left, right string
		visible     bool
	}{
		{ScanProgress{}, 0, "Preparing mod checks…", "0 of 0 mods  ·  0%", false},
		{ScanProgress{Serial: 1, Total: -1}, 0, "Scanning local files…", "", true},
		{ScanProgress{Serial: 1, Checked: 7, Total: 10, Current: "VIbrant"}, .7, "Checking VIbrant…", "7 of 10 mods  ·  70%", true},
		{ScanProgress{Serial: 1, Checked: 3, Total: 10, Stopped: true, Finished: now}, .3, "Check stopped", "3 of 10 mods  ·  30%", true},
		{ScanProgress{Serial: 1, Total: 0, Finished: now}, 1, "Check complete", "0 of 0 mods  ·  100%", true},
		{ScanProgress{Serial: 1, Total: 10, Checked: 10, Finished: now.Add(-4 * time.Second)}, 1, "Check complete", "10 of 10 mods  ·  100%", false},
	} {
		l, r := tc.p.labels()
		if tc.p.fraction() != tc.fraction || l != tc.left || r != tc.right || tc.p.visible(now) != tc.visible {
			t.Errorf("unexpected progress: %+v: fraction %v, labels %q %q, visible %v", tc.p, tc.p.fraction(), l, r, tc.p.visible(now))
		}
	}
}

func TestCachedScanProgressAndRestart(t *testing.T) {
	root := t.TempDir()
	local(t, root, "scripts/One.lua", "-- @version v1.0.0\n-- @repo https://github.com/example/One")
	local(t, root, "scripts/Two.lua", "-- @version v1.0.0\n-- @repo https://github.com/example/Two")
	rows, warn := scan(root, nil)
	if warn != "" || len(rows) != 2 {
		t.Fatalf("fixture scan: %v %s", rows, warn)
	}
	originalData := data
	data = t.TempDir()
	defer func() { data = originalData }()
	a := &App{cfg: Settings{Runner: root}, cache: map[string]CachedResult{}}
	for _, r := range rows {
		if r.Kind != "mod" {
			t.Fatal(r.Kind)
		}
		r.Status = "Up to date"
		a.cache[cacheKey(root, r)] = CachedResult{Row: r, Time: time.Now()}
	}
	for serial := uint64(1); serial <= 2; serial++ {
		if err := a.start(false); err != nil {
			t.Fatal(err)
		}
		deadline := time.Now().Add(5 * time.Second)
		for {
			_, _, _, busy, p := a.snapshot()
			if !busy {
				if p.Serial != serial || p.Checked != 2 || p.Total != 2 || p.Stopped || p.Finished.IsZero() {
					t.Fatalf("bad completed scan: %+v", p)
				}
				break
			}
			if time.Now().After(deadline) {
				a.stop()
				t.Fatal("cached scan did not finish")
			}
			time.Sleep(time.Millisecond)
		}
	}
}
