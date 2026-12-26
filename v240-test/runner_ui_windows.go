package main

import (
	"strings"
)

func (n *nativeUI) refreshRunnerProfiles(cfg Settings) {
	key := "profiles|" + cfg.Runner
	for _, p := range cfg.Profiles {
		key += "\x00" + p.Name + "\x00" + p.Path
	}
	if key == n.lastProfiles {
		return
	}
	if !strings.EqualFold(n.lastRunner, cfg.Runner) {
		n.lastRunner = cfg.Runner
		n.selectedRel = ""
		set(n.c[repoBox], "")
		// Ensure identical row filenames in two profiles cannot reuse the
		// previous selection's editable link or list rendering.
		n.lastKey = ""
	}
	n.lastProfiles = key
	send(n.c[runnerBox], cbReset, 0, 0)
	if len(cfg.Profiles) == 0 {
		send(n.c[runnerBox], cbAdd, 0, ptr(w(tr("No runners — click Add runner…"))))
		send(n.c[runnerBox], cbSet, 0, 0)
	} else {
		for _, p := range cfg.Profiles {
			send(n.c[runnerBox], cbAdd, 0, ptr(w(p.Name+"  —  "+p.Path)))
		}
		if i := profileIndex(cfg.Profiles, cfg.Runner); i >= 0 {
			send(n.c[runnerBox], cbSet, i, 0)
		}
	}
}

func (n *nativeUI) setRunnerRename(on bool, name string) {
	n.renamingRunner = on
	if on {
		call(u32, "ShowWindow", n.c[runnerBox], 0)
		set(n.c[runnerRename], name)
		call(u32, "ShowWindow", n.c[runnerRename], 5)
		set(n.c[renameBtn], "Save")
		set(n.c[removeBtn], "Cancel")
		call(u32, "SetFocus", n.c[runnerRename])
		send(n.c[runnerRename], 0xb1, 0, ^uintptr(0))
	} else {
		call(u32, "ShowWindow", n.c[runnerRename], 0)
		call(u32, "ShowWindow", n.c[runnerBox], 5)
		set(n.c[renameBtn], "Rename")
		set(n.c[removeBtn], "Remove")
	}
}

func (n *nativeUI) startSelectedRunner() {
	cfg, _, _, _, _ := n.app.snapshot()
	n.refresh()
	if cfg.Runner == "" {
		return
	}
	if e := n.app.start(false); e != nil {
		n.app.mu.Lock()
		n.app.progress = "Runner unavailable: " + e.Error()
		n.app.mu.Unlock()
	}
	n.refresh()
}

func (n *nativeUI) paintCheckButton(d *drawItem) {
	r := d.Rect
	bg, fg, border := rgb(36, 171, 103), rgb(9, 37, 22), rgb(23, 125, 75)
	if d.State&1 != 0 {
		bg = rgb(24, 145, 82)
	}
	if d.State&4 != 0 {
		bg, fg, border = rgb(222, 226, 223), rgb(113, 122, 116), rgb(195, 202, 197)
		if n.dark {
			bg, fg, border = darkPanel(), rgb(145, 139, 159), darkBorder()
		}
	}
	fillColor(d.DC, r, bg)
	brush := call(g32, "CreateSolidBrush", border)
	if brush != 0 {
		call(u32, "FrameRect", d.DC, ptr(&r), brush)
		call(g32, "DeleteObject", brush)
	}
	call(g32, "SetBkMode", d.DC, 1)
	call(g32, "SetTextColor", d.DC, fg)
	call(g32, "SelectObject", d.DC, n.updateFont)
	call(u32, "DrawTextW", d.DC, ptr(w(get(d.Hwnd))), ^uintptr(0), ptr(&r), 0x1|0x4|0x20|0x800)
	if d.State&0x10 != 0 {
		r.L += 3
		r.R -= 3
		r.T += 3
		r.B -= 3
		call(u32, "DrawFocusRect", d.DC, ptr(&r))
	}
}
