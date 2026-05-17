package main 

import  (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
)

func loadImage(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("could not open file: %w", err)
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("could not decode image: %w", err)
	}
	return img, nil
}

func main() {
	img, err := loadImage("test.jpg")
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}

	bounds := img.Bounds()
	fmt.Printf("Image loaded: %d x %d pixels \n", bounds.Max.X, bounds.Max.Y)
}
