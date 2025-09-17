// process.go
package main

import "image"

// ProcessImage takes an image, applies transform and quantization, returns result
func ProcessImage(img image.Image, transformFactor float64, quantLevels int) image.Image {
	transformed := Transform(img, transformFactor)
	quantized := Quantize(transformed, quantLevels)
	return quantized
}
