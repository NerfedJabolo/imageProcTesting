// quantize.go
package main

import (
	"image"
	"image/color"
	"math"
)

// Quantize reduces the number of color levels in the image
func Quantize(img image.Image, levels int) image.Image {
	bounds := img.Bounds()
	result := image.NewRGBA(bounds)

	step := 255.0 / float64(levels-1)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := img.At(x, y)
			r, g, b, a := c.RGBA()

			// Convert to 8-bit
			r8 := uint8(r >> 8)
			g8 := uint8(g >> 8)
			b8 := uint8(b >> 8)
			a8 := uint8(a >> 8)

			// Quantize each channel
			qr := quantizeValue(r8, step)
			qg := quantizeValue(g8, step)
			qb := quantizeValue(b8, step)

			result.Set(x, y, color.RGBA{qr, qg, qb, a8})
		}
	}

	return result
}

func quantizeValue(value uint8, step float64) uint8 {
	level := math.Round(float64(value) / step)
	return uint8(math.Min(level*step, 255))
}
