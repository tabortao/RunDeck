// Package icon draws RunDeck's mark: three stacked bars with status dots,
// as a template image for the tray, in color for the window and the exe.
// It has no UI dependency, so the icon generator can use it too.
package icon

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
)

// insideRoundRect reports whether a point lies inside a rounded rectangle.
func insideRoundRect(x, y, w, h, r float64) bool {
	if x < 0 || y < 0 || x > w || y > h {
		return false
	}
	if r <= 0 {
		return true
	}
	cx, cy := x, y
	switch {
	case x < r && y < r:
		cx, cy = r, r
	case x > w-r && y < r:
		cx, cy = w-r, r
	case x < r && y > h-r:
		cx, cy = r, h-r
	case x > w-r && y > h-r:
		cx, cy = w-r, h-r
	default:
		return true
	}
	dx, dy := x-cx, y-cy
	return dx*dx+dy*dy <= r*r
}

// drawMask paints shape at 4x and downsamples, so the icon stays smooth at
// 16 points.
func drawMask(size int, shape func(x, y, w, h float64) bool) *image.Alpha {
	const ss = 4
	big := image.NewAlpha(image.Rect(0, 0, size*ss, size*ss))
	for y := 0; y < size*ss; y++ {
		for x := 0; x < size*ss; x++ {
			if shape((float64(x)+0.5)/ss, (float64(y)+0.5)/ss, float64(size), float64(size)) {
				big.SetAlpha(x, y, color.Alpha{A: 255})
			}
		}
	}
	small := image.NewAlpha(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			sum := 0
			for dy := 0; dy < ss; dy++ {
				for dx := 0; dx < ss; dx++ {
					sum += int(big.AlphaAt(x*ss+dx, y*ss+dy).A)
				}
			}
			small.SetAlpha(x, y, color.Alpha{A: uint8(sum / (ss * ss))})
		}
	}
	return small
}

// deckBars draws the three bars with the dots that stand for running apps.
func deckBars(x, y, w, h float64) bool {
	unit := w / 32.0
	for i := 0; i < 3; i++ {
		bx, bw := 7*unit, 18*unit
		by, bh := (6.5+float64(i)*7.0)*unit, 5*unit
		if x >= bx && x <= bx+bw && y >= by && y <= by+bh {
			return true
		}
		cy := (9.0 + float64(i)*7.0) * unit
		dx, dy := x-5.0*unit, y-cy
		if dx*dx+dy*dy <= 1.6*unit*1.6*unit {
			return true
		}
	}
	return false
}

// PNG draws the mark: a black template image the system tints, or the
// indigo tile with white bars.
func PNG(size int, colored bool) []byte {
	mask := drawMask(size, deckBars)
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	if !colored {
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				img.SetNRGBA(x, y, color.NRGBA{A: mask.AlphaAt(x, y).A})
			}
		}
		return encode(img)
	}

	tile := drawMask(size, func(x, y, w, h float64) bool { return insideRoundRect(x, y, w, h, w*0.22) })
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			a := tile.AlphaAt(x, y).A
			if a == 0 {
				continue
			}
			r, g, b := uint8(79), uint8(70), uint8(229)
			if m := mask.AlphaAt(x, y).A; m > 0 {
				f := float32(m) / 255
				r = uint8(float32(r)*(1-f) + 255*f)
				g = uint8(float32(g)*(1-f) + 255*f)
				b = uint8(float32(b)*(1-f) + 255*f)
			}
			img.SetNRGBA(x, y, color.NRGBA{R: r, G: g, B: b, A: a})
		}
	}
	return encode(img)
}

func encode(img image.Image) []byte {
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

// ICO packs the colored mark at the given sizes into a Windows icon file,
// with each image stored as PNG (Windows Vista and later read that).
func ICO(sizes ...int) []byte {
	var images [][]byte
	for _, s := range sizes {
		images = append(images, PNG(s, true))
	}

	var out bytes.Buffer
	_ = binary.Write(&out, binary.LittleEndian, uint16(0)) // reserved
	_ = binary.Write(&out, binary.LittleEndian, uint16(1)) // type: icon
	_ = binary.Write(&out, binary.LittleEndian, uint16(len(images)))

	offset := 6 + 16*len(images)
	for i, data := range images {
		s := sizes[i]
		w, h := byte(s), byte(s)
		if s >= 256 {
			w, h = 0, 0 // 0 means 256 in an icon directory
		}
		out.Write([]byte{w, h, 0, 0})
		_ = binary.Write(&out, binary.LittleEndian, uint16(1))  // planes
		_ = binary.Write(&out, binary.LittleEndian, uint16(32)) // bits per pixel
		_ = binary.Write(&out, binary.LittleEndian, uint32(len(data)))
		_ = binary.Write(&out, binary.LittleEndian, uint32(offset))
		offset += len(data)
	}
	for _, data := range images {
		out.Write(data)
	}
	return out.Bytes()
}
