// transform_test.go
package main

import (
	"image"
	"image/color"
	"testing"
)

// Test 3: Transform funktsioon (factor=2.0) - Kontrollida, et heleduse suurendamine töötab
func TestTransformBrighten(t *testing.T) {
	// Loo testpilt
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{100, 100, 100, 255})
	img.Set(1, 0, color.RGBA{50, 60, 70, 255})

	// Rakenda heleduse kahekordistamine (factor = 2.0)
	result := Transform(img, 2.0)

	// Kontrolli kahekordistatud väärtusi (klambritult)
	c1 := result.At(0, 0).(color.RGBA)
	if c1.R != 200 || c1.G != 200 || c1.B != 200 {
		t.Errorf("Kõik värviväärtused ei ole kahekordistatud. Expected (200,200,200), got (%d,%d,%d)", c1.R, c1.G, c1.B)
	}

	c2 := result.At(1, 0).(color.RGBA)
	if c2.R != 100 || c2.G != 120 || c2.B != 140 {
		t.Errorf("Kõik värviväärtused ei ole kahekordistatud. Expected (100,120,140), got (%d,%d,%d)", c2.R, c2.G, c2.B)
	}
}
