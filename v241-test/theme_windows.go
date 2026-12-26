package main

import "syscall"

var themeDLL = syscall.NewLazyDLL("uxtheme.dll")
var dwmDLL = syscall.NewLazyDLL("dwmapi.dll")

func darkBody() uintptr   { return rgb(26, 25, 35) }
func darkPanel() uintptr  { return rgb(36, 34, 48) }
func darkText() uintptr   { return rgb(236, 233, 244) }
func darkBorder() uintptr { return rgb(75, 70, 91) }

func fillColor(dc uintptr, r rect, color uintptr) {
	b := call(g32, "CreateSolidBrush", color)
	if b != 0 {
		call(u32, "FillRect", dc, ptr(&r), b)
		call(g32, "DeleteObject", b)
	}
}
func windowTheme(h uintptr, name string) {
	if h == 0 || themeDLL.NewProc("SetWindowTheme").Find() != nil {
		return
	}
	if name == "" {
		call(themeDLL, "SetWindowTheme", h, 0, 0)
	} else {
		call(themeDLL, "SetWindowTheme", h, ptr(w(name)), 0)
	}
}
func (n *nativeUI) applyTheme(dark bool) {
	n.dark = dark
	n.bodyBrush = n.lightBodyBrush
	if dark {
		n.bodyBrush = n.darkBodyBrush
	}
	if dwmDLL.NewProc("DwmSetWindowAttribute").Find() == nil {
		var enabled int32
		if dark {
			enabled = 1
		}
		if call(dwmDLL, "DwmSetWindowAttribute", n.hwnd, 20, ptr(&enabled), 4) != 0 {
			call(dwmDLL, "DwmSetWindowAttribute", n.hwnd, 19, ptr(&enabled), 4)
		}
	}
	mode, combo := "", ""
	if dark {
		mode = "DarkMode_Explorer"
		combo = "DarkMode_CFD"
	}
	for _, id := range []int{modList, repoBox, runnerRename, deepCheck, preCheck, hubCheck} {
		windowTheme(n.c[id], mode)
	}
	windowTheme(send(n.c[modList], lvm+31, 0, 0), mode)
	windowTheme(n.c[viewCombo], combo)
	windowTheme(n.c[languageCombo], combo)
	windowTheme(n.c[runnerBox], combo)
	bg, fg := rgb(255, 255, 255), rgb(0, 0, 0)
	grid := uintptr(1)
	if dark {
		bg, fg = darkPanel(), darkText()
		grid = 0
	}
	send(n.c[modList], lvm+1, 0, bg)
	send(n.c[modList], lvm+36, 0, fg)
	send(n.c[modList], lvm+38, 0, bg)
	send(n.c[modList], lvm+54, 1, grid)
	for _, id := range []int{chooseBtn, renameBtn, removeBtn, checkBtn, cancelBtn, linkBtn, openBtn, themeBtn, moreModsBtn, appButton, githubAuthButton} {
		style := uintptr(0)
		if dark || id == checkBtn || (id == appButton && n.appButtonYellow) {
			style = 0xb
		}
		send(n.c[id], 0xf4, style, 1)
	}
	label := "Dark mode"
	if dark {
		label = "Light mode"
	}
	set(n.c[themeBtn], label)
	call(u32, "RedrawWindow", n.hwnd, 0, 0, 0x1|0x4|0x80|0x100)
}
func (n *nativeUI) paintDarkButton(d *drawItem) {
	b := d.Rect
	bg := darkPanel()
	if d.CtlID == appButton {
		bg = rgb(46, 39, 64)
	}
	if d.State&1 != 0 {
		bg = rgb(61, 53, 79)
	}
	fg := darkText()
	if d.State&4 != 0 {
		fg = rgb(145, 139, 159)
	}
	fillColor(d.DC, b, bg)
	brush := call(g32, "CreateSolidBrush", darkBorder())
	if brush != 0 {
		call(u32, "FrameRect", d.DC, ptr(&b), brush)
		call(g32, "DeleteObject", brush)
	}
	call(g32, "SetBkMode", d.DC, 1)
	call(g32, "SetTextColor", d.DC, fg)
	call(g32, "SelectObject", d.DC, n.font)
	call(u32, "DrawTextW", d.DC, ptr(w(get(d.Hwnd))), ^uintptr(0), ptr(&b), 0x1|0x4|0x20|0x800)
	if d.State&0x10 != 0 {
		b.L += 3
		b.R -= 3
		b.T += 3
		b.B -= 3
		call(u32, "DrawFocusRect", d.DC, ptr(&b))
	}
}
func (n *nativeUI) paintDarkHeader(d *nmcustomdraw) uintptr {
	if d.Stage == 1 {
		return 0x20
	}
	if d.Stage != 0x10001 {
		return 0
	}
	if d.Item >= uintptr(len(rowColumnLabels)) {
		return 0
	}
	r := d.Rect
	fillColor(d.DC, r, rgb(47, 44, 61))
	line := r
	line.L = line.R - 1
	fillColor(d.DC, line, darkBorder())
	line = r
	line.T = line.B - 1
	fillColor(d.DC, line, darkBorder())
	r.L += int32(n.scale(6))
	call(g32, "SelectObject", d.DC, n.font)
	call(g32, "SetBkMode", d.DC, 1)
	call(g32, "SetTextColor", d.DC, darkText())
	call(u32, "DrawTextW", d.DC, ptr(w(n.rowOrder.label(int(d.Item)))), ^uintptr(0), ptr(&r), 0x4|0x20|0x8000)
	return 4
}
func (n *nativeUI) paintDarkCheck(d *nmcustomdraw) uintptr {
	if d.Stage != 1 {
		return 0
	}
	r := d.Rect
	fillColor(d.DC, r, darkBody())
	sz := int32(n.scale(14))
	x := r.L + 1
	y := r.T + (r.B-r.T-sz)/2
	box := rect{x, y, x + sz, y + sz}
	checked := send(d.Hdr.HwndFrom, 0xf0, 0, 0) == 1
	fill := darkPanel()
	if checked {
		fill = rgb(117, 89, 180)
	}
	fillColor(d.DC, box, fill)
	b := call(g32, "CreateSolidBrush", rgb(135, 122, 159))
	if b != 0 {
		call(u32, "FrameRect", d.DC, ptr(&box), b)
		call(g32, "DeleteObject", b)
	}
	call(g32, "SetBkMode", d.DC, 1)
	call(g32, "SetTextColor", d.DC, darkText())
	call(g32, "SelectObject", d.DC, n.font)
	if checked {
		call(u32, "DrawTextW", d.DC, ptr(w("✓")), ^uintptr(0), ptr(&box), 0x1|0x4|0x20)
	}
	r.L = box.R + int32(n.scale(6))
	if call(u32, "IsWindowEnabled", d.Hdr.HwndFrom) == 0 {
		call(g32, "SetTextColor", d.DC, rgb(145, 139, 159))
	}
	call(u32, "DrawTextW", d.DC, ptr(w(get(d.Hdr.HwndFrom))), ^uintptr(0), ptr(&r), 0x4|0x20|0x800)
	if call(u32, "GetFocus") == d.Hdr.HwndFrom {
		call(u32, "DrawFocusRect", d.DC, ptr(&r))
	}
	return 4
}
