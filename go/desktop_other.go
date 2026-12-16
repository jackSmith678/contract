//go:build !windows

package main

import (
	"log"
	"os/exec"
	"runtime"
)

func desktopError(err error) { log.Print(err) }

func open(path string) error {
	command := "xdg-open"
	if runtime.GOOS == "darwin" {
		command = "open"
	}
	cmd := exec.Command(command, path)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}
