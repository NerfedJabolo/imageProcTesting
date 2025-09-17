// main_test.go
package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"
)

// Test 1: LoadImage funktsioon - Kontrollida, et pilt laetakse failist õigesti
func TestLoadImage(t *testing.T) {
	// Loo ajutine testpilt
	testImg := image.NewRGBA(image.Rect(0, 0, 10, 10))
	testImg.Set(5, 5, color.RGBA{255, 0, 0, 255})

	// Salvesta testpilt ajutisse faili
	tempFile := "test_input.png"
	file, err := os.Create(tempFile)
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	err = png.Encode(file, testImg)
	file.Close()
	if err != nil {
		t.Fatalf("Failed to encode test image: %v", err)
	}
	defer os.Remove(tempFile)

	// Testi LoadImage funktsiooni
	loadedImg, err := LoadImage(tempFile)
	if err != nil {
		t.Errorf("LoadImage failed: %v", err)
	}

	if loadedImg == nil {
		t.Error("LoadImage returned nil image")
	}

	// Kontrolli mõõtmeid
	bounds := loadedImg.Bounds()
	if bounds.Max.X != 10 || bounds.Max.Y != 10 {
		t.Errorf("Expected 10x10 image, got %dx%d", bounds.Max.X, bounds.Max.Y)
	}
}

// Test 2: SavePNG funktsioon - Kontrollida, et pilt salvestatakse PNG formaadis
func TestSavePNG(t *testing.T) {
	// Loo testpilt
	testImg := image.NewRGBA(image.Rect(0, 0, 5, 5))
	testImg.Set(2, 2, color.RGBA{0, 255, 0, 255})

	// Salvesta pilt
	tempFile := "test_output.png"
	err := SavePNG(testImg, tempFile)
	if err != nil {
		t.Errorf("SavePNG failed: %v", err)
	}
	defer os.Remove(tempFile)

	// Kontrolli, kas fail eksisteerib
	if _, err := os.Stat(tempFile); os.IsNotExist(err) {
		t.Error("PNG fail ei loodud kettale")
	}
}
