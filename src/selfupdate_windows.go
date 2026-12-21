package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type updateResult struct {
	offer *AppOffer
	err   error
}

// Use a copy of the currently running trusted executable as the helper. The
// downloaded executable is not run until its checksum and PE format pass and
// the original process has completely exited.
func stageAppUpdate(o *AppOffer) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	b, sha, e := downloadAppUpdate(ctx, o)
	if e != nil {
		return e
	}
	return stageReplacement(b, sha, o.Tag)
}

func stageReplacement(b []byte, sha, tag string) error {
	target, e := os.Executable()
	if e != nil {
		return e
	}
	target, e = filepath.Abs(target)
	if e != nil || !regularExe(target) {
		return fail("Cannot safely replace the running VItal executable")
	}
	destination := latestAppPath(target, tag)
	if destination != target {
		if _, e := os.Lstat(destination); !os.IsNotExist(e) {
			return fail("The latest version filename already exists; close VItal and choose which copy to keep.")
		}
	}
	stage, e := os.CreateTemp(filepath.Dir(target), ".vital-next-*.exe")
	if e != nil {
		return fmt.Errorf("VItal is in a folder that cannot be updated: %w", e)
	}
	stagePath := stage.Name()
	success := false
	defer func() {
		if !success {
			_ = os.Remove(stagePath)
		}
	}()
	_, e = stage.Write(b)
	ce := stage.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	root := filepath.Join(data, "updates")
	if e = os.MkdirAll(root, 0700); e != nil {
		return e
	}
	// Remove only old helper folders that VItal created; a running helper is
	// left alone. The previous working EXE is retained until successful GUI startup.
	if entries, e := os.ReadDir(root); e == nil {
		for _, v := range entries {
			if v.IsDir() && strings.HasPrefix(v.Name(), "apply-") {
				if st, e := v.Info(); e == nil && time.Since(st.ModTime()) > 48*time.Hour && !isReparse(st) {
					_ = os.RemoveAll(filepath.Join(root, v.Name()))
				}
			}
		}
	}
	helperDir, e := os.MkdirTemp(root, "apply-")
	if e != nil {
		return e
	}
	defer func() {
		if !success {
			_ = os.RemoveAll(helperDir)
		}
	}()
	helper := filepath.Join(helperDir, "helper.exe")
	src, e := os.Open(target)
	if e != nil {
		return e
	}
	defer src.Close()
	f, e := os.OpenFile(helper, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	_, e = io.Copy(f, src)
	ce = f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	_ = src.Close()
	cmd := exec.Command(helper, "--vital-apply-update", strconv.Itoa(os.Getpid()), target, stagePath, sha, destination)
	cmd.Dir = helperDir
	if e = cmd.Start(); e != nil {
		return e
	}
	// Wait for the helper to open and validate the parent process. It cannot
	// install anything before the parent exits.
	deadline := time.Now().Add(12 * time.Second)
	for time.Now().Before(deadline) {
		if msg, e := os.ReadFile(filepath.Join(helperDir, "error.txt")); e == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			return fail(string(msg))
		}
		if _, e := os.Stat(filepath.Join(helperDir, "ready")); e == nil {
			success = true
			_ = cmd.Process.Release()
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	return fail("The VItal update helper did not start. The current version was kept.")
}
func processPath(h syscall.Handle) string {
	buf := make([]uint16, 32768)
	size := uint32(len(buf))
	if call(k32, "QueryFullProcessImageNameW", uintptr(h), 0, ptr(&buf[0]), ptr(&size)) == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:size])
}
func launchUpdated(path string) error { return launchApp(path) }
func launchApp(path string, args ...string) error {
	cmd := exec.Command(path, args...)
	cmd.Dir = filepath.Dir(path)
	if e := cmd.Start(); e != nil {
		return e
	}
	_ = cmd.Process.Release()
	return nil
}
func applyAppUpdate(args []string) (err error) {
	if len(args) != 5 {
		return fail("Invalid updater arguments")
	}
	pid, e := strconv.ParseUint(args[0], 10, 32)
	if e != nil || pid == 0 {
		return fail("Invalid updater parent")
	}
	target, stage, sha, destination := args[1], args[2], args[3], args[4]
	if !filepath.IsAbs(target) || !filepath.IsAbs(stage) || !strings.EqualFold(filepath.Dir(target), filepath.Dir(stage)) ||
		!strings.HasPrefix(filepath.Base(stage), ".vital-next-") || !regularExe(target) || !regularExe(stage) || digestSHA256("sha256:"+sha) != sha || sha == "" {
		return fail("Invalid updater file paths")
	}
	if destination != target && (!filepath.IsAbs(destination) || !strings.EqualFold(filepath.Dir(destination), filepath.Dir(target)) ||
		!versionedAppName.MatchString(filepath.Base(target)) || !versionedAppName.MatchString(filepath.Base(destination))) {
		return fail("Invalid latest VItal filename")
	}
	self, e := os.Executable()
	if e != nil {
		return e
	}
	dir := filepath.Dir(self)
	if !strings.EqualFold(filepath.Base(self), "helper.exe") || !strings.HasPrefix(filepath.Base(dir), "apply-") {
		return fail("Invalid updater helper location")
	}
	parent, e := syscall.OpenProcess(0x100000|0x1000, false, uint32(pid))
	if e != nil {
		return e
	}
	defer syscall.CloseHandle(parent)
	if !strings.EqualFold(filepath.Clean(processPath(parent)), filepath.Clean(target)) {
		return fail("Updater parent is not the running VItal executable")
	}
	// Confirm the helper is a byte-for-byte copy of the current executable.
	old, e := fileHash(target)
	if e != nil {
		return e
	}
	me, e := fileHash(self)
	if e != nil || old != me {
		return fail("Updater helper did not match the running VItal")
	}
	st, e := os.Stat(stage)
	if e != nil || st.Size() <= 0 || st.Size() > maxAppDownload {
		return fail("Staged update has an invalid size")
	}
	staged, e := os.ReadFile(stage)
	if e != nil {
		return e
	}
	if hash(staged) != sha || len(staged) > maxAppDownload {
		return fail("Staged update failed checksum verification")
	}
	if e = validAppPE(staged); e != nil {
		return e
	}
	if e = save(filepath.Join(dir, "paths.json"), updatePaths{Target: target, Destination: destination}); e != nil {
		return e
	}
	if e = os.WriteFile(filepath.Join(dir, "ready"), []byte("ready"), 0600); e != nil {
		return e
	}
	defer os.Remove(stage)
	event, e := syscall.WaitForSingleObject(parent, 90000)
	if e != nil || event != 0 {
		return fail("Original VItal did not close; no replacement was performed")
	}
	// Recheck the files after waiting, before modifying the installation.
	current, e := fileHash(target)
	if e != nil || current != old {
		return fail("The original executable changed during the update")
	}
	next, e := fileHash(stage)
	if e != nil || next != sha {
		return fail("The staged executable changed during the update")
	}
	backup := target + ".previous-" + filepath.Base(dir) + ".exe"
	if e = replaceAndLaunchTo(target, stage, backup, destination, launchUpdated); e != nil {
		// Restore/relaunch the old app if possible. Do not launch unverified bytes.
		if v, he := fileHash(target); he == nil && v == old {
			_ = launchApp(target, "--vital-skip-rename")
		}
		return e
	}
	return nil
}
func handleUpdaterArgs() bool {
	if len(os.Args) < 2 || os.Args[1] != "--vital-apply-update" {
		return false
	}
	e := applyAppUpdate(os.Args[2:])
	if e != nil {
		if path, pe := os.Executable(); pe == nil && strings.EqualFold(filepath.Base(path), "helper.exe") && strings.HasPrefix(filepath.Base(filepath.Dir(path)), "apply-") {
			_ = os.WriteFile(filepath.Join(filepath.Dir(path), "error.txt"), []byte(e.Error()), 0600)
			if _, re := os.Stat(filepath.Join(filepath.Dir(path), "ready")); re == nil {
				alert(0, "VItal update could not finish.\r\n"+e.Error())
			}
		} else {
			alert(0, e.Error())
		}
	}
	return true
}

// Older updaters install in-place. On the first successful startup migrate
// the old versioned name using the same verified, rollback-safe helper.
func migrateAppFilename() bool {
	if len(os.Args) > 1 && os.Args[1] == "--vital-skip-rename" {
		return false
	}
	target, e := os.Executable()
	if e != nil || latestAppPath(target, version) == target {
		return false
	}
	b, e := os.ReadFile(target)
	if e != nil || len(b) > maxAppDownload || validAppPE(b) != nil {
		return false
	}
	return stageReplacement(b, hash(b), version) == nil
}
