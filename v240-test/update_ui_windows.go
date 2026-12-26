package main

import (
	"syscall"
	"unsafe"
)

const statusColumn = 3

type lvHitTest struct {
	Pt                   point
	Flags                uint32
	Item, SubItem, Group int32
}

type drawItem struct {
	CtlType, CtlID, ItemID, Action, State uint32
	Hwnd, DC                              uintptr
	Rect                                  rect
	Data                                  uintptr
}

func (n *nativeUI) updateHit(p point) (int, int) {
	hit := lvHitTest{Pt: p, Item: -1, SubItem: -1}
	send(n.c[modList], lvm+57, 0, ptr(&hit)) // LVM_SUBITEMHITTEST
	return int(hit.Item), int(hit.SubItem)
}

// The regular report view remains intact, including keyboard selection,
// scroll behavior and accessible status text. The cursor signals the action.
var listUpdateSubclass = syscall.NewCallback(func(h uintptr, m uint32, wp, lp, id, ref uintptr) uintptr {
	if m == wmNotify && lp != 0 && ui != nil && ui.dark {
		d := (*nmcustomdraw)(unsafe.Pointer(lp))
		if d.Hdr.Code == -12 && d.Hdr.HwndFrom == send(h, lvm+31, 0, 0) {
			return ui.paintDarkHeader(d)
		}
	}
	if m == 0x20 && ui != nil && ui.handCursor != 0 { // WM_SETCURSOR
		var p point
		if call(u32, "GetCursorPos", ptr(&p)) != 0 && call(u32, "ScreenToClient", h, ptr(&p)) != 0 {
			i, sub := ui.updateHit(p)
			if i >= 0 && i < len(ui.rows) && sub == statusColumn && ui.rows[i].Update {
				call(u32, "SetCursor", ui.handCursor)
				return 1
			}
		}
	}
	return call(cc, "DefSubclassProc", h, uintptr(m), wp, lp)
})

func (n *nativeUI) yellowButton(dc uintptr, bounds rect, text string, pressed, focused bool) {
	if bounds.R <= bounds.L || bounds.B <= bounds.T {
		return
	}
	saved := call(g32, "SaveDC", dc)
	if saved == 0 {
		return
	}
	fill := rgb(255, 215, 66)
	if pressed {
		fill = rgb(236, 180, 27)
	}
	brush := call(g32, "CreateSolidBrush", fill)
	pen := call(g32, "CreatePen", 0, uintptr(n.scale(1)), rgb(196, 145, 21))
	defer func() {
		call(g32, "RestoreDC", dc, saved)
		if brush != 0 {
			call(g32, "DeleteObject", brush)
		}
		if pen != 0 {
			call(g32, "DeleteObject", pen)
		}
	}()
	if brush == 0 || pen == 0 {
		return
	}
	call(g32, "SelectObject", dc, brush)
	call(g32, "SelectObject", dc, pen)
	call(g32, "RoundRect", dc, uintptr(bounds.L), uintptr(bounds.T), uintptr(bounds.R), uintptr(bounds.B), uintptr(n.scale(10)), uintptr(n.scale(10)))
	call(g32, "SelectObject", dc, n.updateFont)
	call(g32, "SetBkMode", dc, 1)
	call(g32, "SetTextColor", dc, rgb(47, 35, 12))
	textRect := bounds
	textRect.L += int32(n.scale(7))
	textRect.R -= int32(n.scale(7))
	call(u32, "DrawTextW", dc, ptr(w(text)), ^uintptr(0), ptr(&textRect), 0x01|0x04|0x20|0x800|0x8000)
	if focused {
		f := bounds
		inset := int32(n.scale(4))
		f.L += inset
		f.R -= inset
		f.T += inset
		f.B -= inset
		call(u32, "DrawFocusRect", dc, ptr(&f))
	}
}

func (n *nativeUI) paintModUpdate(dc uintptr, i int) {
	cell := rect{L: 0, T: statusColumn}
	if send(n.c[modList], lvm+56, uintptr(i), ptr(&cell)) == 0 { // LVM_GETSUBITEMRECT / LVIR_BOUNDS
		return
	}
	// A slightly wider button than the ordinary native status text covers the
	// label while preserving the native row selection outside the button.
	b := cell
	b.L += int32(n.scale(3))
	b.R -= int32(n.scale(2))
	maxRight := b.L + int32(n.scale(211))
	if b.R > maxRight {
		b.R = maxRight
	}
	height := int32(n.scale(31))
	if height > cell.B-cell.T-int32(n.scale(4)) {
		height = cell.B - cell.T - int32(n.scale(4))
	}
	b.T = cell.T + (cell.B-cell.T-height)/2
	b.B = b.T + height
	if b.R-b.L < int32(n.scale(46)) || height < int32(n.scale(18)) {
		return
	}
	saved := call(g32, "SaveDC", dc)
	if saved == 0 {
		return
	}
	defer call(g32, "RestoreDC", dc, saved)
	call(g32, "IntersectClipRect", dc, uintptr(cell.L), uintptr(cell.T), uintptr(cell.R), uintptr(cell.B))
	n.yellowButton(dc, b, tr("UPDATE AVAILABLE ↗"), false, false)
}

func (n *nativeUI) setAppUpdateButton(text string, yellow bool, enabled bool) {
	h := n.c[appButton]
	style := uintptr(0) // BS_PUSHBUTTON
	n.appButtonYellow = yellow
	if yellow || n.dark {
		style = 0xb // BS_OWNERDRAW
	}
	if call(u32, "GetWindowLongW", h, ^uintptr(15))&0xf != style { // GWL_STYLE = -16
		send(h, 0xf4, style, 1) // BM_SETSTYLE
	}
	set(h, text)
	enable := uintptr(0)
	if enabled {
		enable = 1
	}
	call(u32, "EnableWindow", h, enable)
	call(u32, "InvalidateRect", h, 0, 1)
}

func (n *nativeUI) paintAppUpdate(d *drawItem) {
	if d.Hwnd != n.c[appButton] {
		return
	}
	// Fill the button's surrounding corners with the existing header color.
	call(u32, "FillRect", d.DC, ptr(&d.Rect), n.headerBrush)
	n.yellowButton(d.DC, d.Rect, get(d.Hwnd), d.State&1 != 0, d.State&0x10 != 0)
}
