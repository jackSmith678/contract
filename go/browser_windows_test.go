//go:build !webview

package main

import (
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func TestBrowserEvent(t *testing.T) {
	home := filepath.Join(t.TempDir(), "商品 资料")
	first, err := browserEvent(home)
	check(t, err)
	if first == 0 {
		t.Fatal("missing initial event")
	}
	defer windows.CloseHandle(first)

	other, err := browserEvent(home + "-other")
	check(t, err)
	if other == 0 {
		t.Fatal("different data directories shared an event")
	}
	defer windows.CloseHandle(other)

	second, err := browserEvent(home)
	check(t, err)
	if second != 0 {
		windows.CloseHandle(second)
		t.Fatal("second launch did not reuse the running instance")
	}
	assertWait := func(event windows.Handle, want uint32) {
		t.Helper()
		state, err := windows.WaitForSingleObject(event, 0)
		check(t, err)
		if state != want {
			t.Fatalf("wait status %d, want %d", state, want)
		}
	}
	assertWait(first, windows.WAIT_OBJECT_0)
	assertWait(first, uint32(windows.WAIT_TIMEOUT))
	assertWait(other, uint32(windows.WAIT_TIMEOUT))
}
