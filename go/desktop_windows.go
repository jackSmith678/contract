package main

import (
	"fmt"
	"runtime"
	"syscall"

	"golang.org/x/sys/windows"
)

func desktopError(err error) {
	message, _ := windows.UTF16PtrFromString(err.Error())
	title, _ := windows.UTF16PtrFromString("contractG · 合同工作台")
	windows.MessageBox(0, message, title, windows.MB_ICONERROR)
}

func open(path string) error {
	target, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	// Shell handlers can use COM. Balance both successful return codes on this thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	err = windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED|windows.COINIT_DISABLE_OLE1DDE)
	if err == nil || err == syscall.Errno(windows.S_FALSE) {
		defer windows.CoUninitialize()
	}
	if err := windows.ShellExecute(0, nil, target, nil, nil, windows.SW_SHOWNORMAL); err != nil {
		return fmt.Errorf("无法打开 %s，%w", path, err)
	}
	return nil
}
