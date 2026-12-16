//go:build (darwin && cgo) || webview

package main

import (
	"unsafe"

	wv "github.com/webview/webview_go"
)

var setupDesktop = func(unsafe.Pointer) {}

func window(link string, a *App) {
	w := wv.New(false)
	defer w.Destroy()
	setupDesktop(w.Window())
	w.SetTitle("contractG  ·  合同工作台")
	w.SetSize(1000, 680, wv.HintMin)
	w.SetSize(1360, 860, wv.HintNone)
	a.quit = func() { w.Dispatch(w.Terminate) }
	w.Navigate(link)
	w.Run()
}
