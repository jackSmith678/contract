//go:build !darwin || !cgo

package main

import (
	"context"
	"fmt"
	"os/exec"
)

func renderPage(ctx context.Context, path, page, prefix string) error {
	b, e := exec.CommandContext(ctx, "pdftoppm", "-jpeg", "-jpegopt", "quality=88", "-r", "180", "-singlefile", "-f", page, "-l", page, path, prefix).CombinedOutput()
	if e != nil {
		return fmt.Errorf("图片式 PDF 需要 Poppler (pdftoppm) %w %s", e, b)
	}
	return nil
}
