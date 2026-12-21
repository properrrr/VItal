package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestOutstandingUpdateNotice(t *testing.T) {
	root := t.TempDir()
	rel := "plugins/VanIty.asi"
	local(t, root, rel, "old")
	rows, _ := scan(root, nil)
	r := rows[0]
	old := r
	old.Installed, old.Latest = "v1.0", "v2.0"
	markStatus(&old, true)
	old.LocalHash = hash([]byte("old"))
	cfg := Settings{Deep: true}
	prev := CachedResult{Row: old, Time: time.Now().Add(-14 * 24 * time.Hour), Deep: true}
	if !priorUpdateApplies(root, r, prev, cfg) {
		t.Fatal("unchanged binary should retain alert even after two weeks")
	}
	visible := previousUpdateRow(prev, "refresh incomplete")
	if !visible.Update || !strings.Contains(visible.Evidence, "Last verified") || !strings.Contains(visible.Evidence, "refresh incomplete") {
		t.Fatal(visible)
	}
	changed := r
	changed.Repo = "other/repo"
	if priorUpdateApplies(root, changed, prev, cfg) {
		t.Fatal("changed repo retained alert")
	}
	if priorUpdateApplies(root, r, prev, Settings{IncludePre: true, Deep: true}) {
		t.Fatal("changed channel retained alert")
	}
	// Simulate a same-length replacement even if timestamps are identical.
	f := filepath.Join(root, rel)
	st, _ := os.Stat(f)
	if err := os.WriteFile(f, []byte("new"), 0600); err != nil {
		t.Fatal(err)
	}
	_ = os.Chtimes(f, st.ModTime(), st.ModTime())
	if priorUpdateApplies(root, r, prev, cfg) {
		t.Fatal("replacement binary retained old alert")
	}
	if !incompleteUpdateRefresh(Row{Status: "GitHub check failed"}) ||
		incompleteUpdateRefresh(Row{Status: "Up to date"}) {
		t.Fatal("refresh state policy")
	}
}

func TestAppUpdateNoticeTag(t *testing.T) {
	for _, tc := range []struct{ tag, current, want string }{
		{"v2.2.5", "2.2.4", "v2.2.5"},
		{"v2.2.5", "2.2.5", ""},
		{"v2.2.5", "2.3.0", ""},
		{"https://bad.example", "2.2.4", ""},
		{"v2.3.0-beta", "2.2.4", ""},
	} {
		if got := outstandingAppTag(tc.tag, tc.current); got != tc.want {
			t.Fatal(tc, got)
		}
	}
}
