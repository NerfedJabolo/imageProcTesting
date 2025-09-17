// process_test.go
package main

import (
	"image"
	"image/color"
	"testing"
)

// Test 5: ProcessImage funktsioon - Kontrollida, et kombineeritud töötlus töötab
func TestProcessImage(t *testing.T) {
	// Loo testpilt
	img := image.NewRGBA(image.Rect(0, 0, 3, 3))
	img.Set(0, 0, color.RGBA{100, 100, 100, 255})
	img.Set(1, 1, color.RGBA{50, 50, 50, 255})
	img.Set(2, 2, color.RGBA{200, 200, 200, 255})

	// Töötle pilt: transform factor=2.0 ja quantize 2 tasemele
	result := ProcessImage(img, 2.0, 2)

	// Kontrolli, et Transform ja Quantize rakenduvad järjestikku
	// (100,100,100) * 2.0 = (200,200,200) -> quantize 2 tasemele = (255,255,255)
	c1 := result.At(0, 0).(color.RGBA)
	if c1.R != 255 || c1.G != 255 || c1.B != 255 {
		t.Errorf("Transform ja Quantize ei rakendunud õigesti. Oodati (255,255,255), sai (%d,%d,%d)", c1.R, c1.G, c1.B)
	}

	// (50,50,50) * 2.0 = (100,100,100) -> quantize 2 tasemele = (0,0,0)
	c2 := result.At(1, 1).(color.RGBA)
	if c2.R != 0 || c2.G != 0 || c2.B != 0 {
		t.Errorf("Transform ja Quantize ei rakendunud õigesti. Oodati (0,0,0), sai (%d,%d,%d)", c2.R, c2.G, c2.B)
	}

	// (200,200,200) * 2.0 = (400,400,400) klambitud (255,255,255) -> quantize = (255,255,255)
	c3 := result.At(2, 2).(color.RGBA)
	if c3.R != 255 || c3.G != 255 || c3.B != 255 {
		t.Errorf("Transform ja Quantize ei rakendunud õigesti. Oodati (255,255,255), sai (%d,%d,%d)", c3.R, c3.G, c3.B)
	}
}

// Test 6: clamp funktsioon - Kontrollida, et väärtuste piiramine töötab
func TestClamp(t *testing.T) {
	// Testi negatiivseid väärtusi
	if clamp(-10) != 0 {
		t.Errorf("Negatiivsed väärtused peaksid olema 0. clamp(-10) = %d, oodati 0", clamp(-10))
	}

	if clamp(-0.5) != 0 {
		t.Errorf("Negatiivsed väärtused peaksid olema 0. clamp(-0.5) = %d, oodati 0", clamp(-0.5))
	}

	// Testi väärtusi üle 255
	if clamp(300) != 255 {
		t.Errorf("Väärtused üle 255 peaksid olema 255. clamp(300) = %d, oodati 255", clamp(300))
	}

	if clamp(255.5) != 255 {
		t.Errorf("Väärtused üle 255 peaksid olema 255. clamp(255.5) = %d, oodati 255", clamp(255.5))
	}

	// Testi normaalseid väärtusi
	if clamp(128) != 128 {
		t.Errorf("Normaalsed väärtused peaksid jääma samaks. clamp(128) = %d, oodati 128", clamp(128))
	}

	if clamp(0) != 0 {
		t.Errorf("Normaalsed väärtused peaksid jääma samaks. clamp(0) = %d, oodati 0", clamp(0))
	}

	if clamp(255) != 255 {
		t.Errorf("Normaalsed väärtused peaksid jääma samaks. clamp(255) = %d, oodati 255", clamp(255))
	}
}
