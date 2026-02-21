package main

import (
	"fmt"
	"os"

	"fileforge-api/imagecore"
)

func main() {
	var input []byte
	var inputFile string
	var err error

	// Try to find a test image file
	testFiles := []string{"input.heic", "input.png", "input.jpg", "input.webp"}
	for _, file := range testFiles {
		input, err = os.ReadFile(file)
		if err == nil {
			inputFile = file
			break
		}
	}

	if len(input) == 0 {
		fmt.Println("Error: No test image found. Please provide one of:", testFiles)
		return
	}

	img, format, err := imagecore.LoadImage(input)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Loaded %s (%s)\n", inputFile, format)

	resized := imagecore.Resize(img, 800, 0)

	out, err := imagecore.Encode(resized, imagecore.FormatWEBP, 85)
	if err != nil {
		panic(err)
	}

	err = os.WriteFile("output.webp", out, 0644)
	if err != nil {
		panic(err)
	}

	fmt.Println("Saved output.webp")
}