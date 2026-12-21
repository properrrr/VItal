package main

import (
	"context"
	"path/filepath"
	"strings"
	"time"
)

func (n *nativeUI) startAppCheck() {
	if n.appChecking || n.appInstalling {
		return
	}
	n.appChecking = true
	n.syncAppActivity()
	if n.appNoticeTag == "" {
		var savedTag string
		_ = load(filepath.Join(data, "app-update-notice.json"), &savedTag)
		n.appNoticeTag = outstandingAppTag(savedTag, version)
	}
	if n.appNoticeTag != "" {
		set(n.c[appState], "VItal "+n.appNoticeTag+" available · verifying…")
		n.setAppUpdateButton("UPDATE AVAILABLE ↗", true, false)
	} else {
		set(n.c[appState], "Checking for VItal updates…")
		n.setAppUpdateButton("Check VItal updates", false, false)
	}
	ch := make(chan updateResult, 1)
	n.appUpdates = ch
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		o, e := checkAppUpdate(ctx)
		ch <- updateResult{o, e}
	}()
}
func (n *nativeUI) promptAppUpdate() {
	if n.appOffer == nil || n.appInstalling || n.appPrompting {
		return
	}
	n.appPrompting = true
	defer func() { n.appPrompting = false }()
	o := n.appOffer
	if !o.automatic() {
		if confirm(n.hwnd, "VItal "+o.Tag+" is available. A verified automatic-download asset is not published.\r\n\r\nOpen the official GitHub release?") {
			call(shell, "ShellExecuteW", n.hwnd, ptr(w("open")), ptr(w(o.Page)), 0, 0, 1)
		}
		return
	}
	if !confirm(n.hwnd, "A new version of VItal is available!\r\n\r\nInstalled: v"+version+"\r\nAvailable: "+o.Tag+"\r\n\r\nDownload, verify and restart VItal now? Your game and mod files will not be changed.") {
		return
	}
	n.appInstalling = true
	n.syncAppActivity()
	set(n.c[appState], "Downloading and verifying VItal…")
	n.setAppUpdateButton("Updating VItal…", true, false)
	ch := make(chan error, 1)
	n.appDownload = ch
	go func() { ch <- stageAppUpdate(o) }()
}
func (n *nativeUI) appUpdateTick() bool {
	if n.appChecking {
		select {
		case result := <-n.appUpdates:
			n.appChecking = false
			n.syncAppActivity()
			if result.err != nil {
				if n.appNoticeTag != "" {
					set(n.c[appState], "VItal "+n.appNoticeTag+" available · last known")
					n.setAppUpdateButton("UPDATE AVAILABLE ↗", true, true)
				} else {
					if strings.Contains(result.err.Error(), "HTTP 404") {
						set(n.c[appState], "VItal release feed not published")
					} else {
						set(n.c[appState], "VItal update check unavailable")
					}
					n.setAppUpdateButton("Check VItal updates", false, true)
				}
			} else {
				n.appOffer = result.offer
				n.appNoticeTag = ""
				if n.appOffer != nil {
					n.appNoticeTag = n.appOffer.Tag
				}
				// Persist only the announcement; automatic install still requires
				// fresh official release metadata and SHA-256 verification.
				_ = save(filepath.Join(data, "app-update-notice.json"), n.appNoticeTag)
				if n.appOffer == nil {
					set(n.c[appState], "VItal is up to date")
					n.setAppUpdateButton("Check VItal updates", false, true)
				} else {
					set(n.c[appState], "VItal "+n.appOffer.Tag+" is available")
					n.setAppUpdateButton("UPDATE AVAILABLE ↗", true, true)
					n.promptAppUpdate()
				}
			}
		default:
		}
	}
	if n.appInstalling {
		select {
		case e := <-n.appDownload:
			n.appInstalling = false
			n.syncAppActivity()
			if e != nil {
				set(n.c[appState], "VItal update failed — retry available")
				n.setAppUpdateButton("Retry VItal update", true, true)
				alert(n.hwnd, "VItal could not finish downloading or preparing the update. Your current version remains installed.\r\n\r\n"+e.Error())
			} else {
				// The helper is waiting for this process to exit; quitting releases the
				// instance lock so the newly installed copy can reopen normally.
				n.app.stop()
				call(u32, "DestroyWindow", n.hwnd)
				return true
			}
		default:
		}
	}
	return false
}
