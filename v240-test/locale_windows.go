package main

import "syscall"

func windowsLanguage() string {
    buf := make([]uint16, 85)
    if k32.NewProc("GetUserDefaultLocaleName").Find() != nil { return "en" }
    // Prefer the Windows display language (rather than the regional format).
    if k32.NewProc("GetUserDefaultUILanguage").Find() == nil && k32.NewProc("LCIDToLocaleName").Find() == nil {
        lang := call(k32,"GetUserDefaultUILanguage")
        if lang != 0 && call(k32,"LCIDToLocaleName",lang,ptr(&buf[0]),len(buf),0) != 0 {
            return languageForWindowsLocale(syscall.UTF16ToString(buf))
        }
    }
    if call(k32,"GetUserDefaultLocaleName",ptr(&buf[0]),len(buf)) != 0 {
        return languageForWindowsLocale(syscall.UTF16ToString(buf))
    }
    return "en"
}
func tr(s string) string {
    if ui == nil { return s }
    return translate(ui.language,s)
}
func (n *nativeUI) selectLanguage() {
    i := int(int32(send(n.c[languageCombo],cbGet,0,0)))
    if i < 0 || i >= len(languages) || languages[i].Code == n.language { return }
    if e := n.app.setLanguage(languages[i].Code); e != nil {
        send(n.c[languageCombo],cbSet,languageIndex(n.language),0)
        alert(n.hwnd,e.Error())
        return
    }
    n.language = languages[i].Code
    call(u32,"SetWindowTextW",n.hwnd,ptr(w(tr("VItal by Proper — Mod Update Checker"))))
    // All static text is retained in its canonical English form for re-rendering.
    for h,s := range n.rawLabels { set(h,s) }
    set(n.c[subtitle], "MOD UPDATE CHECKER")
    set(n.c[languageLabel],"Language")
    view := int(int32(send(n.c[viewCombo],cbGet,0,0)))
    n.fillViews(view)
    n.lastProfiles = ""
    n.lastKey = ""
    n.refreshSortHeaders()
    n.refresh()
    call(u32,"RedrawWindow",n.hwnd,0,0,0x1|0x4|0x80|0x100)
}
func (n *nativeUI) fillViews(view int) {
    send(n.c[viewCombo],cbReset,0,0)
    for _, v := range []string{"Installed mods","Updates available","Dependencies","Other files"} {
        send(n.c[viewCombo],cbAdd,0,ptr(w(tr(v))))
    }
    if view < 0 || view > 3 { view = 0 }
    send(n.c[viewCombo],cbSet,view,0)
}
