package main

import (
	"context"
	"time"
)

type githubAuthEvent struct {
	code         string
	credential   githubCredential
	err          error
	finished     bool
	disconnected bool
}

func (n *nativeUI) githubCommand() {
	if n.authCancel != nil {
		n.authCancel()
		n.authCancel = nil
		n.authEvents = nil
		n.authMessage = "GitHub sign-in canceled"
		n.refreshGithubAuth()
		return
	}
	connected, _ := githubAuthSnapshot()
	if connected {
		if !confirm(n.hwnd, "Disconnect GitHub from VItal on this PC? You can reconnect at any time.") {
			return
		}
		n.authMessage = "Disconnecting GitHub…"
		c := make(chan githubAuthEvent, 1)
		n.authEvents = c
		go func() {
			e := disconnectGithub()
			if e == nil {
				resetGithubAccountQuota()
			}
			c <- githubAuthEvent{err: e, finished: true, disconnected: true}
		}()
		n.refreshGithubAuth()
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	n.authCancel = cancel
	n.authMessage = "Requesting GitHub sign-in code…"
	c := make(chan githubAuthEvent, 2)
	n.authEvents = c
	go func() {
		defer cancel()
		credential, e := deviceSignIn(ctx, func(code string) { c <- githubAuthEvent{code: code} })
		c <- githubAuthEvent{credential: credential, err: e, finished: true}
	}()
	n.refreshGithubAuth()
}

func (n *nativeUI) refreshGithubAuth() {
	if n.c[githubAuthLabel] == 0 {
		return
	}
	connected, note := githubAuthSnapshot()
	label := "GitHub: Not connected · 60 requests/hour"
	button := "Connect GitHub"
	if connected {
		label = "GitHub: " + githubQuotaText()
		button = "Disconnect GitHub"
		if note != "" {
			label = note
		}
	}
	if n.authEvents != nil {
		label = n.authMessage
		if n.authCancel != nil {
			button = "Cancel sign-in"
		} else {
			button = "Disconnecting…"
		}
	} else if n.authMessage != "" {
		label = n.authMessage
	}
	if get(n.c[githubAuthLabel]) != tr(label) {
		set(n.c[githubAuthLabel], label)
	}
	if get(n.c[githubAuthButton]) != tr(button) {
		set(n.c[githubAuthButton], button)
	}
	enabled := uintptr(1)
	if n.authEvents != nil && n.authCancel == nil {
		enabled = 0
	}
	call(u32, "EnableWindow", n.c[githubAuthButton], enabled)
}

func (n *nativeUI) githubAuthTick() {
	if n.authEvents != nil {
		select {
		case event := <-n.authEvents:
			if event.code != "" {
				n.authMessage = "Enter " + event.code + " at github.com/login/device"
				n.refreshGithubAuth()
				// The Connect GitHub click explicitly initiated this external sign-in.
				if call(shell, "ShellExecuteW", n.hwnd, ptr(w("open")), ptr(w(githubDevicePage)), 0, 0, 1) <= 32 {
					n.authMessage = "Open github.com/login/device · enter " + event.code
				}
			}
			if event.finished {
				n.authEvents = nil
				if n.authCancel != nil {
					n.authCancel()
					n.authCancel = nil
				}
				if event.err == nil && !event.disconnected {
					event.err = setGithubCredential(event.credential)
					if event.err == nil {
						resetGithubAccountQuota()
						n.authRecheck = true
						n.authMessage = ""
					}
				}
				if event.err != nil {
					n.authMessage = githubSignInError(event.err)
				} else {
					n.authMessage = ""
				}
			}
		default:
		}
	}
	if n.authRecheck {
		cfg, _, _, busy, _ := n.app.snapshot()
		if !busy && !n.appChecking && !n.appInstalling {
			n.authRecheck = false
			n.startAppCheck()
			if cfg.Runner != "" {
				_ = n.app.start(true)
			}
		}
	}
	n.refreshGithubAuth()
}
