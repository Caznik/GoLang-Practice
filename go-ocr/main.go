package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"

	"github.com/otiai10/gosseract/v2"
)

func preprocessImage(inputPath, outputPath string) error {
	// Read image
	file, err := os.Open(inputPath)
	if err != nil {
		return err
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return err
	}

	// Convert to grayscale and increase contrast
	bounds := img.Bounds()
	grayImg := image.NewGray(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			originalColor := img.At(x, y)
			grayColor := color.GrayModel.Convert(originalColor).(color.Gray)

			// Increase contrast (simple threshold)
			if grayColor.Y < 128 {
				grayColor.Y = 0
			} else {
				grayColor.Y = 255
			}

			grayImg.Set(x, y, grayColor)
		}
	}

	// Save preprocessed image
	outFile, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer outFile.Close()

	return png.Encode(outFile, grayImg)
}

func main() {
	// Preprocess the image
	preprocessedPath := "test.png"
	if err := preprocessImage("test.png", preprocessedPath); err != nil {
		log.Fatalf("Error preprocessing image: %v", err)
	}

	// Run OCR on preprocessed image
	client := gosseract.NewClient()
	defer client.Close()

	client.SetTessdataPrefix("C:/msys64/ucrt64/share/tessdata")
	client.SetLanguage("eng")
	client.SetPageSegMode(gosseract.PSM_AUTO)

	if err := client.SetImage(preprocessedPath); err != nil {
		log.Fatalf("Error setting image: %v", err)
	}

	text, err := client.Text()
	if err != nil {
		log.Fatalf("Error extracting text: %v", err)
	}

	fmt.Println("=== OCR Result ===")
	fmt.Println(text)
}
