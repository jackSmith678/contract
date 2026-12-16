//go:build !webview

package main

import (
	"crypto/sha256"
	"fmt"
	"strings"

	"golang.org/x/sys/windows"
)

// A second launch asks the existing process to reopen its own private URL.
// Windows releases the named event when the last handle closes.
func browserEvent(home string) (windows.Handle, error) {
	key := sha256.Sum256([]byte(strings.ToLower(home)))
	name, err := windows.UTF16PtrFromString(fmt.Sprintf(`Local\contractG-%x`, key))
	if err != nil {
		return 0, err
	}
	event, err := windows.CreateEvent(nil, 0, 0, name)
	if err == windows.ERROR_ALREADY_EXISTS {
		defer windows.CloseHandle(event)
		return 0, windows.SetEvent(event)
	}
	return event, err
}

func window(link string, a *App) {
	event, err := browserEvent(a.base)
	if err != nil {
		desktopError(err)
		return
	}
	if event == 0 {
		return
	}
	defer windows.CloseHandle(event)
	if err := open(link); err != nil {
		desktopError(err)
		return
	}
	for {
		if _, err := windows.WaitForSingleObject(event, windows.INFINITE); err != nil {
			desktopError(err)
			return
		}
		// A failed reopen must not disconnect tabs that are already in use.
		if err := open(link); err != nil {
			desktopError(err)
		}
	}
}
