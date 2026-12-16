//go:build !windows && (!darwin || !cgo) && !webview

package main

import "fmt"

func window(link string, a *App) {
	if open(link) != nil {
		fmt.Println(link)
	}
	select {}
}
