package main

import (
	"os"
	"os/exec"
	"syscall"
)

func hide(c *exec.Cmd)             {}
func isReparse(i os.FileInfo) bool { return false }
func lockInstance(p string) (func(), error) {
	f, e := os.OpenFile(p, os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return nil, e
	}
	if e = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		f.Close()
		return nil, e
	}
	return func() { f.Close() }, nil
}
func embeddedVersion(p string) string { return "" }

func moveNoReplace(from, to string) error {
	if e := os.Link(from, to); e != nil {
		return e
	}
	if e := os.Remove(from); e != nil {
		_ = os.Remove(to)
		return e
	}
	return nil
}
