//go:build ignore

package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

var (
	blue = color.NRGBA{0x2f, 0x7c, 0xf6, 0xff}
	card = color.NRGBA{0xff, 0xff, 0xff, 0xff}
)

func inRoundedRect(x, y, cx, cy, hw, hh, r float64) bool {
	dx := math.Abs(x-cx) - (hw - r)
	dy := math.Abs(y-cy) - (hh - r)
	if dx < 0 {
		dx = 0
	}
	if dy < 0 {
		dy = 0
	}
	return dx*dx+dy*dy <= r*r
}

func rotatedRect(x, y, cx, cy, hw, hh, r, angle float64) bool {
	c, s := math.Cos(angle), math.Sin(angle)
	dx, dy := x-cx, y-cy
	rx := dx*c + dy*s
	ry := -dx*s + dy*c
	return inRoundedRect(rx, ry, 0, 0, hw, hh, r)
}

func render(size int, maskable bool, rounded bool) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	scale := float64(size) / 100.0
	for py := 0; py < size; py++ {
		for px := 0; px < size; px++ {
			// 3x3 supersampling for smooth edges.
			var rSum, gSum, bSum, aSum float64
			for sy := 0; sy < 3; sy++ {
				for sx := 0; sx < 3; sx++ {
					x := float64(px) + (float64(sx)+0.5)/3
					y := float64(py) + (float64(sy)+0.5)/3
					nx, ny := x/scale, y/scale

					var out color.NRGBA
					add := func(c color.NRGBA) {
						out.R = c.R
						out.G = c.G
						out.B = c.B
						out.A = c.A
					}
					insideBg := true
					if rounded {
						insideBg = inRoundedRect(nx, ny, 50, 50, 50, 50, 24)
					}
					if insideBg {
						add(blue)
					}
					// Two cards forming the brand mark.
					scaleCard := 1.0
					if maskable {
						scaleCard = 0.78
					}
					tx := 50 + (nx-50)/scaleCard
					ty := 50 + (ny-50)/scaleCard
					card1 := rotatedRect(tx, ty, 40, 46, 14, 22, 4, -10*math.Pi/180)
					card2 := rotatedRect(tx, ty, 61, 54, 14, 22, 4, 8*math.Pi/180)
					if card1 && card2 {
						add(color.NRGBA{0xd6, 0xe5, 0xff, 0xff})
					} else if card2 {
						add(card)
					} else if card1 {
						add(color.NRGBA{0xbf, 0xd9, 0xff, 0xff})
					}
					rSum += float64(out.R)
					gSum += float64(out.G)
					bSum += float64(out.B)
					aSum += float64(out.A)
				}
			}
			img.SetNRGBA(px, py, color.NRGBA{
				R: uint8(math.Round(rSum / 9)),
				G: uint8(math.Round(gSum / 9)),
				B: uint8(math.Round(bSum / 9)),
				A: uint8(math.Round(aSum / 9)),
			})
		}
	}
	return img
}

func writePNG(path string, img image.Image) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		panic(err)
	}
	f, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	if err := png.Encode(f, img); err != nil {
		panic(err)
	}
	if err := f.Close(); err != nil {
		panic(err)
	}
}

func main() {
	out := "web/static"
	writePNG(filepath.Join(out, "icon-192.png"), render(192, false, true))
	writePNG(filepath.Join(out, "icon-512.png"), render(512, false, true))
	writePNG(filepath.Join(out, "icon-maskable-512.png"), render(512, true, false))
	writePNG(filepath.Join(out, "apple-touch-icon.png"), render(180, true, false))
}
