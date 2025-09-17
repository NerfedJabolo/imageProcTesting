// transform.go
package main

import (
	"image"
	"image/color"
)

// Transform applies a simple brightness multiplication to each pixel
func Transform(img image.Image, factor float64) image.Image {
	bounds := img.Bounds()
	result := image.NewRGBA(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := img.At(x, y)
			r, g, b, a := c.RGBA()

			// Convert to 8-bit and apply transform
			r8 := clamp(float64(r>>8) * factor)
			g8 := clamp(float64(g>>8) * factor)
			b8 := clamp(float64(b>>8) * factor)
			a8 := uint8(a >> 8)

			result.Set(x, y, color.RGBA{r8, g8, b8, a8})
		}
	}

	return result
}

func clamp(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}
