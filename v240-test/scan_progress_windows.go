package main

import (
	"math"
	"time"
)

const scanTimerID = 2

type scanProgressUI struct {
	progress  ScanProgress
	visible   bool
	displayed float64
	started   time.Time
}

func (n *nativeUI) refreshScanProgress(p ScanProgress) {
	now := time.Now()
	u := &n.scanUI
	if p.Serial != u.progress.Serial {
		u.displayed = 0
		u.started = now
	}
	u.progress = p
	visible := p.visible(now)
	if visible != u.visible {
		u.visible = visible
		n.layout()
		show := uintptr(0)
		if visible {
			show = 5
		}
		for _, id := range []int{scanText, scanCount, scanBar} {
			call(u32, "ShowWindow", n.c[id], show)
		}
		if visible {
			call(u32, "SetTimer", n.hwnd, scanTimerID, 40, 0)
		} else {
			call(u32, "KillTimer", n.hwnd, scanTimerID)
		}
		call(u32, "InvalidateRect", n.hwnd, 0, 1)
	}
	if !visible {
		return
	}
	left, right := p.labels()
	if get(n.c[scanText]) != tr(left) {
		set(n.c[scanText], left)
	}
	if get(n.c[scanCount]) != tr(right) {
		set(n.c[scanCount], right)
	}
	n.animateScanProgress()
}

func (n *nativeUI) animateScanProgress() {
	u := &n.scanUI
	if !u.visible {
		return
	}
	target := u.progress.fraction()
	// Ease toward real completed work; never animate ahead of it.
	u.displayed += (target - u.displayed) * .28
	if math.Abs(target-u.displayed) < .002 {
		u.displayed = target
	}
	call(u32, "InvalidateRect", n.c[scanBar], 0, 0)
}

func (n *nativeUI) paintScanProgress(d *drawItem) {
	bounds := d.Rect
	width := int(bounds.R - bounds.L)
	if width < 1 {
		return
	}
	fill := func(r rect, color uintptr) {
		if r.R <= r.L {
			return
		}
		b := call(g32, "CreateSolidBrush", color)
		if b != 0 {
			call(u32, "FillRect", d.DC, ptr(&r), b)
			call(g32, "DeleteObject", b)
		}
	}
	track := rgb(226, 226, 231)
	color := rgb(32, 27, 48)
	if n.dark {
		track = rgb(57, 51, 74)
		color = rgb(166, 140, 221)
	}
	fill(bounds, track)
	u := &n.scanUI // Midnight navy #201B30
	if u.progress.Total < 0 && u.progress.Finished.IsZero() {
		// No fake percentage while discovering the local files.
		segment := width / 5
		if segment < 1 {
			segment = 1
		}
		phase := math.Mod(time.Since(u.started).Seconds(), 1.6) / 1.6
		x := int(phase*float64(width+segment)) - segment
		r := bounds
		r.L += int32(x)
		r.R = r.L + int32(segment)
		if r.L < bounds.L {
			r.L = bounds.L
		}
		if r.R > bounds.R {
			r.R = bounds.R
		}
		fill(r, color)
		return
	}
	if !u.progress.Finished.IsZero() && !u.progress.Stopped {
		color = rgb(43, 130, 80)
	}
	bounds.R = bounds.L + int32(math.Round(float64(width)*u.displayed))
	fill(bounds, color)
}
