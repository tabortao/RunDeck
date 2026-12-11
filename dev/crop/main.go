// Command crop copies a rectangle of a PNG, for looking closely at a
// rendered dialog.
//
//	go run ./dev/crop in.png out.png x y w h [scale]
package main

import (
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"strconv"
)

func atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		fmt.Println("crop:", err)
		os.Exit(1)
	}
	return n
}

func main() {
	if len(os.Args) < 7 {
		fmt.Println("usage: crop in.png out.png x y w h [scale]")
		os.Exit(1)
	}
	in, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Println("crop:", err)
		os.Exit(1)
	}
	defer in.Close()
	src, err := png.Decode(in)
	if err != nil {
		fmt.Println("crop:", err)
		os.Exit(1)
	}
	x, y, w, h := atoi(os.Args[3]), atoi(os.Args[4]), atoi(os.Args[5]), atoi(os.Args[6])
	scale := 1
	if len(os.Args) > 7 {
		scale = atoi(os.Args[7])
	}
	dst := image.NewNRGBA(image.Rect(0, 0, w*scale, h*scale))
	for j := 0; j < h*scale; j++ {
		for i := 0; i < w*scale; i++ {
			dst.Set(i, j, src.At(x+i/scale, y+j/scale))
		}
	}
	out, err := os.Create(os.Args[2])
	if err != nil {
		fmt.Println("crop:", err)
		os.Exit(1)
	}
	defer out.Close()
	_ = draw.Draw
	if err := png.Encode(out, dst); err != nil {
		fmt.Println("crop:", err)
		os.Exit(1)
	}
}
