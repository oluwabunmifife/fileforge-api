package main

import (
	"fmt"
	"os"

	"fileforge-api/imagecore"
)

func main() {
	input, _ := os.ReadFile("input.heic")

	img, format, err := imagecore.LoadImage(input)
	if err != nil {
		panic(err)
	}

	fmt.Println("Loaded format:", format)

	resized := imagecore.Resize(img, 800, 0)

	out, err := imagecore.Encode(resized, imagecore.FormatJPEG, 85)
	if err != nil {
		panic(err)
	}

	os.WriteFile("output.jpg", out, 0644)

	fmt.Println("Saved output.jpg")
}