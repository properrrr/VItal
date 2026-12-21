package main

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"unsafe"
)

func hide(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}
func isReparse(i os.FileInfo) bool {
	s, ok := i.Sys().(*syscall.Win32FileAttributeData)
	return ok && s.FileAttributes&0x400 != 0
}
func lockInstance(p string) (func(), error) {
	f, e := os.OpenFile(p, os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return nil, e
	}
	k := syscall.NewLazyDLL("kernel32.dll")
	proc := k.NewProc("LockFileEx")
	var o syscall.Overlapped
	r, _, err := proc.Call(f.Fd(), 3, 0, 1, 0, uintptr(unsafe.Pointer(&o)))
	if r == 0 {
		f.Close()
		return nil, err
	}
	return func() { f.Close() }, nil
}

func embeddedVersion(p string) string {
	v := syscall.NewLazyDLL("version.dll")
	path, e := syscall.UTF16PtrFromString(p)
	if e != nil {
		return ""
	}
	var dummy uint32
	size, _, _ := v.NewProc("GetFileVersionInfoSizeW").Call(uintptr(unsafe.Pointer(path)), uintptr(unsafe.Pointer(&dummy)))
	if size == 0 || size > 1<<20 {
		return ""
	}
	b := make([]byte, size)
	ok, _, _ := v.NewProc("GetFileVersionInfoW").Call(uintptr(unsafe.Pointer(path)), 0, size, uintptr(unsafe.Pointer(&b[0])))
	if ok == 0 {
		return ""
	}
	var out uintptr
	var count uint32
	root, _ := syscall.UTF16PtrFromString("\\")
	ok, _, _ = v.NewProc("VerQueryValueW").Call(uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(root)), uintptr(unsafe.Pointer(&out)), uintptr(unsafe.Pointer(&count)))
	if ok == 0 || out == 0 || count < 52 {
		return ""
	}
	s := (*[13]uint32)(unsafe.Pointer(out))
	if s[0] != 0xfeef04bd || s[2] == 0 && s[3] == 0 {
		return ""
	}
	return fmt.Sprintf("%d.%d.%d.%d", s[2]>>16, s[2]&65535, s[3]>>16, s[3]&65535)
}

func moveNoReplace(from, to string) error {
	a, e := syscall.UTF16PtrFromString(from)
	if e != nil {
		return e
	}
	b, e := syscall.UTF16PtrFromString(to)
	if e != nil {
		return e
	}
	return syscall.MoveFile(a, b)
}
