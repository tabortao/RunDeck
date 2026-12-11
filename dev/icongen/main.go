// Command icongen writes the exe and installer icons from the drawing in
// internal/icon.
//
//	go run ./dev/icongen
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"rundeck/internal/icon"
)

func main() {
	out := "assets"
	if len(os.Args) > 1 {
		out = os.Args[1]
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		fmt.Println("icongen:", err)
		os.Exit(1)
	}

	ico := icon.ICO(16, 20, 24, 32, 40, 48, 64, 128, 256)
	icoPath := filepath.Join(out, "rundeck.ico")
	if err := os.WriteFile(icoPath, ico, 0o644); err != nil {
		fmt.Println("icongen:", err)
		os.Exit(1)
	}

	pngPath := filepath.Join(out, "icon.png")
	if err := os.WriteFile(pngPath, icon.PNG(256, true), 0o644); err != nil {
		fmt.Println("icongen:", err)
		os.Exit(1)
	}
	fmt.Printf("wrote %s (%d bytes), %s\n", icoPath, len(ico), pngPath)
}
