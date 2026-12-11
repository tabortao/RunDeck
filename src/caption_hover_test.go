//go:build windows

package main

import (
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestCaptionHover renders the title bar with the pointer over the close
// button, so the hover backplate and the glyph's color can be checked:
//
//	$env:RUNDECK_SNAP="D:\tmp\snap"; go test -run TestCaptionHover
func TestCaptionHover(t *testing.T) {
	dir := os.Getenv("RUNDECK_SNAP")
	if dir == "" {
		t.Skip("set RUNDECK_SNAP to a folder to write snapshots")
	}
	a, _ := testUI(t)
	tr := ui.NewTester(a.view, 1180, 780)
	defer tr.Close()
	tr.Advance(300e6) // 300ms, so the poll settles

	// The window is 1180 wide: the three 46px buttons end at its right edge.
	if err := tr.Hover("关闭"); err != nil {
		t.Fatalf("hover: %v", err)
	}
	img := tr.Image()
	writePNG(t, filepath.Join(dir, "hover-close.png"), crop(img, 940, 0, 240, 40))
}

// crop keeps a rectangle of the tester's image.
func crop(img image.Image, x, y, w, h int) image.Image {
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	for j := 0; j < h; j++ {
		for i := 0; i < w; i++ {
			out.Set(i, j, img.At(x+i, y+j))
		}
	}
	return out
}
