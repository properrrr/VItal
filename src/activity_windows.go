package main

import "time"

const appActivityTimerID = 3

type activityUI struct {
	visible bool
	started time.Time
}

func (n *nativeUI) syncAppActivity() {
	visible := n.appChecking || n.appInstalling
	if visible == n.appActivity.visible {
		return
	}
	n.appActivity.visible = visible
	h := n.c[appActivityBar]
	if visible {
		n.appActivity.started = time.Now()
		call(u32, "ShowWindow", h, 5)
		call(u32, "SetTimer", n.hwnd, appActivityTimerID, 40, 0)
		n.animateAppActivity()
	} else {
		call(u32, "KillTimer", n.hwnd, appActivityTimerID)
		call(u32, "ShowWindow", h, 0)
		// Erase the former strip with the midnight header background.
		call(u32, "InvalidateRect", n.hwnd, 0, 1)
	}
}

func (n *nativeUI) animateAppActivity() {
	if n.appActivity.visible {
		call(u32, "InvalidateRect", n.c[appActivityBar], 0, 0)
	}
}

func (n *nativeUI) paintAppActivity(d *drawItem) {
	bounds := d.Rect
	fill := func(r rect, color uintptr) {
		if r.R <= r.L || r.B <= r.T {
			return
		}
		b := call(g32, "CreateSolidBrush", color)
		if b != 0 {
			call(u32, "FillRect", d.DC, ptr(&r), b)
			call(g32, "DeleteObject", b)
		}
	}
	// A light neutral track makes the navy moving segment visible
	// even against the existing dark purple header.
	fill(bounds, rgb(213, 211, 225))
	left, right := activitySpan(int(bounds.R-bounds.L), time.Since(n.appActivity.started))
	segment := bounds
	segment.L = bounds.L + int32(left)
	segment.R = bounds.L + int32(right)
	fill(segment, rgb(32, 27, 48))
}
