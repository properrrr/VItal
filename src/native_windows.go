package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"unsafe"
)

var u32 = syscall.NewLazyDLL("user32.dll")
var g32 = syscall.NewLazyDLL("gdi32.dll")
var k32 = syscall.NewLazyDLL("kernel32.dll")
var shell = syscall.NewLazyDLL("shell32.dll")
var ole = syscall.NewLazyDLL("ole32.dll")
var cc = syscall.NewLazyDLL("comctl32.dll")

func call(d *syscall.LazyDLL, n string, args ...uintptr) uintptr {
	r, _, _ := d.NewProc(n).Call(args...)
	return r
}
func w(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(strings.ReplaceAll(s, "\x00", ""))
	return p
}
func ptr[T any](p *T) uintptr { return uintptr(unsafe.Pointer(p)) }
func send(h uintptr, m uint32, a, b uintptr) uintptr {
	return call(u32, "SendMessageW", h, uintptr(m), a, b)
}
func set(h uintptr, s string) { call(u32, "SetWindowTextW", h, ptr(w(s))) }
func get(h uintptr) string {
	n := call(u32, "GetWindowTextLengthW", h)
	b := make([]uint16, n+1)
	call(u32, "GetWindowTextW", h, ptr(&b[0]), n+1)
	return syscall.UTF16ToString(b)
}
func alert(h uintptr, s string) { call(u32, "MessageBoxW", h, ptr(w(s)), ptr(w("VItal")), 0x40) }
func confirm(h uintptr, s string) bool {
	return call(u32, "MessageBoxW", h, ptr(w(s)), ptr(w("VItal")), 0x124) == 6
}
func rgb(r, g, b uintptr) uintptr { return r | g<<8 | b<<16 }

const (
	wsChild   = 0x40000000
	wsVisible = 0x10000000
	wsTab     = 0x10000
	wsBorder  = 0x800000
	wsVScroll = 0x200000
	wmCommand = 0x111
	wmSize    = 5
	wmClose   = 0x10
	wmDestroy = 2
	wmTimer   = 0x113
	wmNotify  = 0x4e
	cbReset   = 0x14b
	cbAdd     = 0x143
	cbGet     = 0x147
	cbSet     = 0x14e
	lvm       = 0x1000
)

type rect struct{ L, T, R, B int32 }
type point struct{ X, Y int32 }
type msg struct {
	H       uintptr
	M       uint32
	W, L    uintptr
	Time    uint32
	P       point
	Private uint32
}
type wndclass struct {
	Size, Style                   uint32
	Proc                          uintptr
	ClsExtra, WndExtra            int32
	Instance, Icon, Cursor, Brush uintptr
	Menu, Class                   *uint16
	SmallIcon                     uintptr
}
type lvcol struct {
	Mask, Fmt                                                          uint32
	CX                                                                 int32
	Text                                                               *uint16
	TextMax, SubItem, Image, Order, MinWidth, DefaultWidth, IdealWidth int32
}
type lvitem struct {
	Mask             uint32
	Item, SubItem    int32
	State, StateMask uint32
	Text             *uint16
	TextMax, Image   int32
	Param            uintptr
	Indent, GroupID  int32
	Columns          uint32
	PColumns, ColFmt uintptr
	Group            int32
}
type browseinfo struct {
	Owner, Root     uintptr
	Display, Title  *uint16
	Flags           uint32
	Callback, Param uintptr
	Image           int32
}
type nativeUI struct {
	app                                           *App
	hwnd, inst, font, big, headerBrush, bodyBrush uintptr
	updateFont, handCursor                        uintptr
	c                                             map[int]uintptr
	dpi                                           int
	rows                                          []Row
	lastKey, selectedRel                          string
	imageList                                     uintptr
	lastRunner                                    string
	lastBusy                                      bool
	brandBitmap                                   uintptr
	appUpdates                                    chan updateResult
	appDownload                                   chan error
	appOffer                                      *AppOffer
	appNoticeTag                                  string
	appChecking, appInstalling, appPrompting      bool
	scanUI                                        scanProgressUI
	appActivity                                   activityUI
}

var ui *nativeUI

const (
	header         = 100
	subtitle       = 101
	runnerBox      = 102
	chooseBtn      = 103
	checkBtn       = 104
	cancelBtn      = 105
	deepCheck      = 106
	preCheck       = 107
	viewCombo      = 108
	countLabel     = 109
	modList        = 110
	detail         = 111
	repoBox        = 112
	linkBtn        = 113
	openBtn        = 114
	statusBar      = 115
	repoLabel      = 116
	appState       = 117
	appButton      = 118
	scanText       = 119
	scanCount      = 120
	scanBar        = 121
	appActivityBar = 122
)

func (n *nativeUI) scale(v int) int { return v * n.dpi / 96 }
func (n *nativeUI) make(id int, cls, txt string, style, ex uintptr) {
	h := call(u32, "CreateWindowExW", ex, ptr(w(cls)), ptr(w(txt)), wsChild|wsVisible|style, 0, 0, 100, 30, n.hwnd, uintptr(id), n.inst, 0)
	if h == 0 {
		panic("Failed creating " + cls)
	}
	n.c[id] = h
	send(h, 0x30, n.font, 1)
}
func (n *nativeUI) label(id int, txt string)  { n.make(id, "STATIC", txt, 0, 0) }
func (n *nativeUI) button(id int, txt string) { n.make(id, "BUTTON", txt, wsTab, 0) }
func (n *nativeUI) edit(id int, txt string, style uintptr) {
	n.make(id, "EDIT", txt, wsTab|style, 0x200)
}
func (n *nativeUI) move(id, x, y, width, height int) {
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}
	call(u32, "MoveWindow", n.c[id], uintptr(n.scale(x)), uintptr(n.scale(y)), uintptr(n.scale(width)), uintptr(n.scale(height)), 1)
}
func (n *nativeUI) setup() {
	n.make(header, "STATIC", "", 0x0e, 0)
	n.initBrand()
	n.label(subtitle, "MOD UPDATE CHECKER    /    v"+version)
	n.label(appState, "VItal update check ready")
	n.button(appButton, "Check VItal updates")
	n.make(appActivityBar, "STATIC", "", 0xd, 0) // SS_OWNERDRAW
	call(u32, "ShowWindow", n.c[appActivityBar], 0)
	cfg, _, _, _, _ := n.app.snapshot()
	n.edit(runnerBox, cfg.Runner, 0x800|0x80)
	n.button(chooseBtn, "Select runner…")
	n.button(checkBtn, "Check for updates")
	n.button(cancelBtn, "Cancel check")
	n.make(deepCheck, "BUTTON", "Match unknown versions (bounded downloads)", wsTab|3, 0)
	n.make(preCheck, "BUTTON", "Include prereleases", wsTab|3, 0)
	if cfg.Deep {
		send(n.c[deepCheck], 0xf1, 1, 0)
	}
	if cfg.IncludePre {
		send(n.c[preCheck], 0xf1, 1, 0)
	}
	n.label(scanText, "")
	n.make(scanCount, "STATIC", "", 2, 0) // SS_RIGHT
	n.make(scanBar, "STATIC", "", 0xd, 0) // SS_OWNERDRAW
	for _, id := range []int{scanText, scanCount, scanBar} {
		call(u32, "ShowWindow", n.c[id], 0)
	}
	n.label(countLabel, "Installed mods")
	n.make(viewCombo, "COMBOBOX", "", wsTab|wsVScroll|3, 0)
	for _, v := range []string{"Installed mods", "Updates available", "Dependencies", "Other files"} {
		send(n.c[viewCombo], cbAdd, 0, ptr(w(v)))
	}
	send(n.c[viewCombo], cbSet, 0, 0)
	n.make(modList, "SysListView32", "", wsTab|wsBorder|1|4|8|0x40, 0)
	call(cc, "SetWindowSubclass", n.c[modList], listUpdateSubclass, 1, 0)
	send(n.c[modList], lvm+54, 0, 0x21)
	for i, v := range []string{"Mod / script", "Installed", "Latest", "Status", "Local file"} {
		c := lvcol{Mask: 7, CX: int32(n.scale(180)), Text: w(v)}
		send(n.c[modList], lvm+97, uintptr(i), ptr(&c))
	}
	n.label(detail, "Select a mod to view its repository and version evidence.")
	n.label(repoLabel, "Repository URL (GitHub)")
	n.edit(repoBox, "", 0x80)
	n.button(linkBtn, "Save link")
	n.button(openBtn, "Open release")
	n.label(statusBar, "Ready")
	n.layout()
	n.refresh()
	call(u32, "SetTimer", n.hwnd, 1, 350, 0)
	if cfg.Runner != "" {
		if e := n.app.start(false); e != nil {
			set(n.c[statusBar], e.Error())
		}
	}
}
func (n *nativeUI) layout() {
	var r rect
	call(u32, "GetClientRect", n.hwnd, ptr(&r))
	W := int(r.R) * 96 / n.dpi
	H := int(r.B) * 96 / n.dpi
	n.move(header, 25, 12, 325, 63)
	n.move(subtitle, 25, 82, 370, 24)
	n.move(appState, W-367, 19, 343, 23)
	n.move(appButton, W-221, 50, 197, 32)
	n.move(appActivityBar, W-221, 91, 197, 5)
	n.move(runnerBox, 24, 129, W-220, 31)
	n.move(chooseBtn, W-187, 129, 163, 31)
	n.move(checkBtn, 24, 172, 170, 32)
	n.move(cancelBtn, 203, 172, 125, 32)
	n.move(deepCheck, 343, 175, 335, 26)
	n.move(preCheck, 688, 175, W-712, 26)
	offset := 0
	if n.scanUI.visible {
		offset = 38
	}
	n.move(scanText, 24, 211, W-290, 22)
	n.move(scanCount, W-260, 211, 236, 22)
	n.move(scanBar, 24, 236, W-48, 7)
	n.move(countLabel, 24, 219+offset, W-270, 26)
	n.move(viewCombo, W-234, 215+offset, 210, 140)
	listH := H - 441 - offset
	if listH < 100 {
		listH = 100
	}
	n.move(modList, 24, 251+offset, W-48, listH)
	total := W - 72
	for i, p := range []int{24, 12, 12, 29, 23} {
		send(n.c[modList], lvm+30, uintptr(i), uintptr(n.scale(total*p/100)))
	}
	y := 251 + offset + listH + 10
	n.move(detail, 24, y, W-48, 42)
	n.move(repoLabel, 24, y+45, W-48, 23)
	n.move(repoBox, 24, y+71, W-360, 32)
	n.move(linkBtn, W-324, y+71, 115, 32)
	n.move(openBtn, W-197, y+71, 173, 32)
	n.move(statusBar, 24, H-31, W-48, 24)
}
func (n *nativeUI) selectedIndex() int { return int(int32(send(n.c[modList], lvm+12, ^uintptr(0), 2))) }
func (n *nativeUI) selection() (Row, bool) {
	i := n.selectedIndex()
	if i < 0 || i >= len(n.rows) {
		return Row{}, false
	}
	return n.rows[i], true
}
func (n *nativeUI) selectedDetail() {
	r, ok := n.selection()
	if !ok {
		set(n.c[detail], "Select a mod to view its repository and version evidence.")
		if n.selectedRel != "" {
			set(n.c[repoBox], "")
			n.selectedRel = ""
		}
		return
	}
	desc := r.Rel
	if r.Source != "" {
		desc += "  |  " + r.Source
	}
	if r.Evidence != "" {
		desc += "  |  " + r.Evidence
	}
	if len(r.Candidates) > 1 {
		var urls []string
		for _, candidate := range r.Candidates {
			urls = append(urls, repositoryURL(candidate))
		}
		desc += "  |  Candidates: " + strings.Join(urls, ", ")
	}
	if r.Kind == "dependency" {
		desc += "  |  Supporting component: not independently checked"
	}
	if r.Update {
		if r.DirectoryID != "" {
			desc += "  |  Click the yellow button for the directory listing"
		} else {
			desc += "  |  Click the yellow update button to open the release"
		}
	}
	if get(n.c[detail]) != desc {
		set(n.c[detail], desc)
	}
	// Preserve the user's repository edit while the background check refreshes rows.
	if n.selectedRel != r.Rel {
		n.selectedRel = r.Rel
		set(n.c[repoBox], repositoryURL(r.Repo))
	} else if get(n.c[repoBox]) == "" && r.Repo != "" {
		set(n.c[repoBox], repositoryURL(r.Repo))
	}
}
func (n *nativeUI) refresh() {
	cfg, all, progress, busy, scan := n.app.snapshot()
	n.refreshScanProgress(scan)
	if n.lastRunner != cfg.Runner {
		n.lastRunner = cfg.Runner
		set(n.c[runnerBox], cfg.Runner)
	}
	view := int32(send(n.c[viewCombo], cbGet, 0, 0))
	var shown []Row
	mods, updates, deps, other := 0, 0, 0, 0
	for _, r := range all {
		if r.Kind == "mod" {
			mods++
			if r.Update {
				updates++
			}
		} else if r.Kind == "dependency" {
			deps++
		} else {
			other++
		}
		if view == 0 && r.Kind == "mod" || view == 1 && r.Kind == "mod" && r.Update || view == 2 && r.Kind == "dependency" || view == 3 && r.Kind == "other" {
			shown = append(shown, r)
		}
	}
	sort.SliceStable(shown, func(i, j int) bool { return shown[i].Update && !shown[j].Update })
	label := fmt.Sprintf("%d installed mods   •   %d updates   •   %d dependencies   •   %d other", mods, updates, deps, other)
	if get(n.c[countLabel]) != label {
		set(n.c[countLabel], label)
	}
	key := fmt.Sprint(view)
	for _, r := range shown {
		key += "|" + r.Rel + "|" + r.Name + "|" + r.Installed + "|" + r.Latest + "|" + r.Status + "|" + r.Repo + "|" + hash(r.Icon)
	}
	if key != n.lastKey {
		selected := ""
		if r, ok := n.selection(); ok {
			selected = r.Rel
		}
		n.lastKey = key
		n.rows = shown
		send(n.c[modList], 0xb, 0, 0)
		send(n.c[modList], lvm+9, 0, 0)
		n.resetImages(shown)
		sel := -1
		for i, r := range shown {
			item := lvitem{Mask: 3, Item: int32(i), Text: w(r.Name), Image: int32(i)}
			send(n.c[modList], lvm+77, 0, ptr(&item))
			for j, v := range []string{r.Installed, r.Latest, r.Status, r.Rel} {
				item := lvitem{SubItem: int32(j + 1), Text: w(v)}
				send(n.c[modList], lvm+116, uintptr(i), ptr(&item))
			}
			if r.Rel == selected {
				sel = i
			}
		}
		if sel < 0 && len(shown) > 0 {
			sel = 0
		}
		if sel >= 0 {
			item := lvitem{State: 3, StateMask: 3}
			send(n.c[modList], lvm+43, uintptr(sel), ptr(&item))
		}
		send(n.c[modList], 0xb, 1, 0)
		call(u32, "InvalidateRect", n.c[modList], 0, 1)
	}
	n.selectedDetail()
	r, ok := n.selection()
	for _, id := range []int{chooseBtn, checkBtn, cancelBtn, deepCheck, preCheck, linkBtn, openBtn, repoBox} {
		enabled := !busy
		switch id {
		case checkBtn:
			enabled = !busy && cfg.Runner != ""
		case cancelBtn:
			enabled = busy
		case linkBtn, repoBox:
			enabled = !busy && ok && r.Kind != "dependency" && !disabledPath(r.Rel)
		case openBtn:
			enabled = ok && (validRepo(r.Repo) || (r.DirectoryID != "" && safeCacheResult(r)))
			label := "Open release"
			if r.DirectoryID != "" {
				label = "Open listing"
			}
			if get(n.c[openBtn]) != label {
				set(n.c[openBtn], label)
			}
		}
		b := uintptr(0)
		if enabled {
			b = 1
		}
		call(u32, "EnableWindow", n.c[id], b)
	}
	if get(n.c[statusBar]) != progress {
		set(n.c[statusBar], progress)
	}
	n.lastBusy = busy
}
func browse(h uintptr) string {
	buf := make([]uint16, 260)
	b := browseinfo{Owner: h, Display: &buf[0], Title: w("Select the runner folder (or mods/plugins/scripts)"), Flags: 0x41}
	p := call(shell, "SHBrowseForFolderW", ptr(&b))
	if p == 0 {
		return ""
	}
	defer call(ole, "CoTaskMemFree", p)
	if call(shell, "SHGetPathFromIDListW", p, ptr(&buf[0])) == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}
func (n *nativeUI) openRow(r Row) {
	link := r.Link
	if r.DirectoryID != "" {
		if !safeCacheResult(r) {
			return
		}
	} else {
		if !validRepo(r.Repo) {
			return
		}
		if link == "" {
			link = releaseIndex(r.Repo)
		}
		if link != releaseIndex(r.Repo) && link != releasePage(r.Repo, r.Latest) {
			return
		}
	}
	ret := call(shell, "ShellExecuteW", n.hwnd, ptr(w("open")), ptr(w(link)), 0, 0, 1)
	if ret <= 32 {
		alert(n.hwnd, "Could not open the browser.\r\n"+link)
	}
}
func (n *nativeUI) command(id, notification int) {
	if id == viewCombo {
		if notification == 1 {
			n.refresh()
		}
		return
	}
	if notification != 0 {
		return
	}
	switch id {
	case appButton:
		if n.appOffer != nil {
			n.promptAppUpdate()
		} else {
			n.startAppCheck()
		}
	case chooseBtn:
		raw := browse(n.hwnd)
		if raw == "" {
			return
		}
		root, e := runnerRoot(raw)
		if e != nil {
			alert(n.hwnd, e.Error())
			return
		}
		e = n.app.updateSettings(func(c *Settings) { c.Runner = root })
		if e != nil {
			alert(n.hwnd, e.Error())
			return
		}
		if e = n.app.start(false); e != nil {
			alert(n.hwnd, e.Error())
		}
	case checkBtn:
		if e := n.app.start(!strings.HasPrefix(get(n.c[statusBar]), "Stopped after")); e != nil {
			alert(n.hwnd, e.Error())
		}
	case cancelBtn:
		n.app.stop()
	case deepCheck, preCheck:
		deep := send(n.c[deepCheck], 0xf0, 0, 0) == 1
		pre := send(n.c[preCheck], 0xf0, 0, 0) == 1
		if e := n.app.updateSettings(func(c *Settings) { c.Deep = deep; c.IncludePre = pre }); e != nil {
			alert(n.hwnd, e.Error())
		}
	case openBtn:
		if r, ok := n.selection(); ok {
			n.openRow(r)
		}
	case linkBtn:
		r, ok := n.selection()
		if !ok || r.Kind == "dependency" || disabledPath(r.Rel) {
			return
		}
		raw := strings.TrimSpace(get(n.c[repoBox]))
		repo := repoFromSourceLink(raw)
		if repo == "" && repoPattern.MatchString(raw) {
			repo = raw
		}
		if !validRepo(repo) {
			alert(n.hwnd, "Enter a GitHub owner/repository or a GitHub repository URL.")
			return
		}
		if e := n.app.updateSettings(func(c *Settings) { c.Mappings[strings.ToLower(c.Runner)+"|"+strings.ToLower(r.Rel)] = repo }); e != nil {
			alert(n.hwnd, e.Error())
			return
		}
		if e := n.app.start(false); e != nil {
			alert(n.hwnd, e.Error())
		}
	}
	n.refresh()
}

type nmhdr struct {
	HwndFrom, IDFrom uintptr
	Code             int32
}
type nmactivate struct {
	Hdr                         nmhdr
	Item, SubItem               int32
	NewState, OldState, Changed uint32
	Pt                          point
	LParam                      uintptr
	KeyFlags                    uint32
}
type nmcustomdraw struct {
	Hdr   nmhdr
	Stage uint32
	DC    uintptr
	Rect  rect
	Item  uintptr
	State uint32
	Param uintptr
}
type nmlvcustomdraw struct {
	Base               nmcustomdraw
	TextColor, BgColor uint32
	SubItem            int32
}

func (n *nativeUI) notify(lp uintptr) uintptr {
	if lp == 0 {
		return 0
	}
	h := (*nmhdr)(unsafe.Pointer(lp))
	if h.HwndFrom != n.c[modList] {
		return 0
	}
	switch h.Code {
	case -2, -3: // NM_CLICK / NM_DBLCLK
		e := (*nmactivate)(unsafe.Pointer(lp))
		// Hit-test the full row: NM_CLICK's item index is not guaranteed
		// to be valid when a report-view subitem is clicked.
		i, sub := n.updateHit(e.Pt)
		if i >= 0 && i < len(n.rows) {
			r := n.rows[i]
			if h.Code == -2 && sub == 3 && r.Update {
				n.openRow(r)
			} else if h.Code == -3 && !(sub == 3 && r.Update) {
				n.openRow(r)
			}
		}
	case -12: // NM_CUSTOMDRAW
		d := (*nmlvcustomdraw)(unsafe.Pointer(lp))
		switch d.Base.Stage {
		case 1:
			return 0x20 // CDRF_NOTIFYITEMDRAW
		case 0x10001:
			if d.Base.Item < uintptr(len(n.rows)) && n.rows[d.Base.Item].Update {
				// Paint after the row, preserving native selection and grid lines.
				return 0x20 | 0x10
			}
			return 0x20
		case 0x10002: // CDDS_ITEMPOSTPAINT
			if d.Base.Item < uintptr(len(n.rows)) && n.rows[d.Base.Item].Update {
				n.paintModUpdate(d.Base.DC, int(d.Base.Item))
			}
		case 0x30001:
			if d.SubItem == 3 && d.Base.Item < uintptr(len(n.rows)) && d.Base.State&1 == 0 {
				r := n.rows[d.Base.Item]
				if r.Update {
					d.TextColor = uint32(rgb(178, 77, 0)) // fallback for a collapsed column
				} else if r.Status == "Up to date" {
					d.TextColor = uint32(rgb(24, 125, 66))
				}
			}
		}
	}
	return 0
}
func wndproc(h uintptr, m uint32, wp, lp uintptr) uintptr {
	n := ui
	if n != nil {
		switch m {
		case wmSize:
			if n.c[statusBar] != 0 {
				n.layout()
			}
			return 0
		case wmCommand:
			if n.c[statusBar] != 0 {
				n.command(int(wp&0xffff), int((wp>>16)&0xffff))
			}
			return 0
		case wmTimer:
			if wp == appActivityTimerID {
				n.animateAppActivity()
				return 0
			}
			if wp == scanTimerID {
				n.animateScanProgress()
				return 0
			}
			if n.c[statusBar] != 0 {
				if n.appUpdateTick() {
					return 0
				}
				n.refresh()
			}
			return 0
		case 0x2b: // WM_DRAWITEM
			if wp == appActivityBar && lp != 0 {
				n.paintAppActivity((*drawItem)(unsafe.Pointer(lp)))
				return 1
			}
			if wp == scanBar && lp != 0 {
				n.paintScanProgress((*drawItem)(unsafe.Pointer(lp)))
				return 1
			}
			if wp == appButton && lp != 0 {
				n.paintAppUpdate((*drawItem)(unsafe.Pointer(lp)))
				return 1
			}
		case wmNotify:
			if n.c[modList] != 0 {
				return n.notify(lp)
			}
			return 0
		case wmClose:
			if n.appInstalling {
				alert(n.hwnd, "Please wait for the VItal update to finish.")
				return 0
			}
			if n.lastBusy {
				n.app.stop()
			}
			call(u32, "DestroyWindow", h)
			return 0
		case wmDestroy:
			call(u32, "PostQuitMessage", 0)
			return 0
		case 0x24:
			if lp != 0 {
				p := (*[5]point)(unsafe.Pointer(lp))
				p[3] = point{int32(n.scale(960)), int32(n.scale(620))}
			}
			return 0
		case 0x14:
			var r rect
			call(u32, "GetClientRect", h, ptr(&r))
			call(u32, "FillRect", wp, ptr(&r), n.bodyBrush)
			r.B = int32(n.scale(112))
			call(u32, "FillRect", wp, ptr(&r), n.headerBrush)
			return 1
		case 0x138:
			if lp == n.c[header] || lp == n.c[subtitle] || lp == n.c[appState] {
				call(g32, "SetTextColor", wp, rgb(219, 192, 255))
				call(g32, "SetBkColor", wp, rgb(32, 25, 48))
				return n.headerBrush
			}
			if lp == n.c[runnerBox] {
				return call(u32, "DefWindowProcW", h, uintptr(m), wp, lp)
			}
			call(g32, "SetTextColor", wp, rgb(37, 31, 50))
			call(g32, "SetBkColor", wp, rgb(245, 243, 249))
			return n.bodyBrush
		}
	}
	return call(u32, "DefWindowProcW", h, uintptr(m), wp, lp)
}
func main() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if handleUpdaterArgs() {
		return
	}
	call(u32, "SetProcessDPIAware")
	call(ole, "CoInitializeEx", 0, 2)
	defer call(ole, "CoUninitialize")
	a, done, e := initApp()
	if e != nil {
		alert(0, e.Error())
		return
	}
	defer done()
	defer func() {
		if r := recover(); r != nil {
			alert(0, fmt.Sprint(r))
		}
	}()
	ic := struct{ Size, ICC uint32 }{8, 1}
	call(cc, "InitCommonControlsEx", ptr(&ic))
	inst := call(k32, "GetModuleHandleW", 0)
	dc := call(u32, "GetDC", 0)
	dpi := int(call(g32, "GetDeviceCaps", dc, 88))
	call(u32, "ReleaseDC", 0, dc)
	if dpi < 96 {
		dpi = 96
	}
	n := &nativeUI{app: a, inst: inst, c: map[int]uintptr{}, dpi: dpi}
	ui = n
	n.bodyBrush = call(g32, "CreateSolidBrush", rgb(245, 243, 249))
	n.headerBrush = call(g32, "CreateSolidBrush", rgb(32, 25, 48))
	font := func(size, weight int) uintptr {
		return call(g32, "CreateFontW", uintptr(int64(-n.scale(size))), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, ptr(w("Segoe UI")))
	}
	n.font = font(15, 400)
	n.big = font(37, 700)
	n.updateFont = font(14, 600)
	n.handCursor = call(u32, "LoadCursorW", 0, 32649)
	icon := call(u32, "LoadIconW", inst, 1)
	if icon == 0 {
		icon = call(u32, "LoadIconW", 0, 32512)
	}
	smallSizeX := call(u32, "GetSystemMetrics", 49)                                  // SM_CXSMICON
	smallSizeY := call(u32, "GetSystemMetrics", 50)                                  // SM_CYSMICON
	smallIcon := call(u32, "LoadImageW", inst, 1, 1, smallSizeX, smallSizeY, 0x8000) // IMAGE_ICON, LR_SHARED
	if smallIcon == 0 {
		smallIcon = icon
	}
	cur := call(u32, "LoadCursorW", 0, 32512)
	cls := w("VItalNativeMain")
	wc := wndclass{Size: uint32(unsafe.Sizeof(wndclass{})), Proc: syscall.NewCallback(wndproc), Instance: inst, Icon: icon, Cursor: cur, Brush: n.bodyBrush, Class: cls, SmallIcon: smallIcon}
	if call(u32, "RegisterClassExW", ptr(&wc)) == 0 {
		alert(0, "Could not register Windows class")
		return
	}
	n.hwnd = call(u32, "CreateWindowExW", 0, ptr(cls), ptr(w("VItal by Proper — Mod Update Checker")), 0xcf0000, 0x80000000, 0x80000000, uintptr(n.scale(1120)), uintptr(n.scale(820)), 0, 0, inst, 0)
	if n.hwnd == 0 {
		alert(0, "Could not create VItal window")
		return
	}
	n.setup()
	call(u32, "ShowWindow", n.hwnd, 5)
	call(u32, "UpdateWindow", n.hwnd)
	// Only after the new GUI opens, retire verified rollback executables.
	if exe, err := os.Executable(); err == nil {
		cleanUpdateBackups(exe, filepath.Join(data, "updates"))
	}
	if migrateAppFilename() {
		return
	}
	n.startAppCheck()
	var message msg
	for {
		r := int32(call(u32, "GetMessageW", ptr(&message), 0, 0, 0))
		if r <= 0 {
			break
		}
		if message.H == n.c[modList] && message.M == 0x100 && message.W == 13 {
			if row, ok := n.selection(); ok && row.Update {
				n.openRow(row)
				continue
			}
		}
		if call(u32, "IsDialogMessageW", n.hwnd, ptr(&message)) == 0 {
			call(u32, "TranslateMessage", ptr(&message))
			call(u32, "DispatchMessageW", ptr(&message))
		}
	}
	if n.imageList != 0 {
		call(cc, "ImageList_Destroy", n.imageList)
	}
	for _, v := range []uintptr{n.font, n.big, n.updateFont, n.brandBitmap, n.bodyBrush, n.headerBrush} {
		call(g32, "DeleteObject", v)
	}
}

func (n *nativeUI) resetImages(ds []Row) {
	size := n.scale(modThumbnailSize)
	if size < 24 {
		size = 24
	}
	list := call(cc, "ImageList_Create", uintptr(size), uintptr(size), 0x20, uintptr(len(ds)+1), 8)
	if list == 0 {
		return
	}
	for _, d := range ds {
		pixels := resizedModArtwork(d.Icon, size)

		var bits uintptr
		bmi := struct {
			Size                   uint32
			Width, Height          int32
			Planes, BitCount       uint16
			Compression, SizeImage uint32
			XP, YP                 int32
			Colors, Important      uint32
		}{Size: 40, Width: int32(size), Height: -int32(size), Planes: 1, BitCount: 32}
		bmp := call(g32, "CreateDIBSection", 0, ptr(&bmi), 0, ptr(&bits), 0, 0)
		if bmp == 0 || bits == 0 {
			if bmp != 0 {
				call(g32, "DeleteObject", bmp)
			}
			continue
		}
		dst := unsafe.Slice((*byte)(unsafe.Pointer(bits)), size*size*4)
		for i := 0; i < len(pixels); i += 4 {
			dst[i], dst[i+1], dst[i+2], dst[i+3] = pixels[i+2], pixels[i+1], pixels[i], 255
		}

		call(cc, "ImageList_Add", list, bmp, 0)
		call(g32, "DeleteObject", bmp)
	}
	old := send(n.c[modList], lvm+3, 1, list)
	n.imageList = list
	if old != 0 {
		call(cc, "ImageList_Destroy", old)
	}
}
