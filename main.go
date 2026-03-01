package main

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
)

func ReadImage(path string) (image.Image, string, error) {
	f, err := os.ReadFile(path)
	if err != nil {
		return nil, "", fmt.Errorf("can't open file: %w", err)
	}

	img, format, err := image.Decode(bytes.NewBuffer(f))

	if err != nil {
		return nil, "", fmt.Errorf("can't decode image: %w", err)
	}

	return img, format, nil

}

func main() {

	img, _, err := ReadImage("./test.png")

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(img)

}
