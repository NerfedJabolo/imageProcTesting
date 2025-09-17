// quantize_test.go
package main

import (
	"image"
	"image/color"
	"testing"
)

// Test 4: Quantize funktsioon (levels=4) - Kontrollida, et kvantiseerimine 4 tasemele töötab
func TestQuantizeFourLevels(t *testing.T) {
	// Loo testpilt
	img := image.NewRGBA(image.Rect(0, 0, 4, 1))
	img.Set(0, 0, color.RGBA{0, 10, 0, 255})      // Must
	img.Set(1, 0, color.RGBA{86, 85, 85, 255})    // Tume hall
	img.Set(2, 0, color.RGBA{165, 170, 170, 255}) // Hele hall
	img.Set(3, 0, color.RGBA{255, 255, 253, 255}) // Valge

	// Kvantiseeri 4 tasemele
	result := Quantize(img, 4)

	// Kontrolli, et värvid on ainult 0, 85, 170, või 255
	expectedValues := []uint8{0, 85, 170, 255}

	for x := 0; x < 4; x++ {
		c := result.At(x, 0).(color.RGBA)

		// Kontrolli, kas värv vastab ühele oodatud kvantiseerimistasemele
		found := false
		for _, exp := range expectedValues {
			if c.R == exp && c.G == exp && c.B == exp {
				found = true
				break
			}
		}

		if !found {
			t.Errorf("Värvid ei ole ainult 0, 85, 170, või 255. Piksel x=%d: (%d,%d,%d)", x, c.R, c.G, c.B)
		}
	}
}
