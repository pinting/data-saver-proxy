package transform

import (
	"bytes"
	"image"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"

	"github.com/pinting/data-saver-proxy/internal/config"
	_ "golang.org/x/image/webp"
)

func compressImage(data []byte, contentType string) ([]byte, string, error) {
	if img, err := parseImage(data); err != nil {
		return []byte{}, contentType, err
	} else if data, contentType, err := encodeImage(img); err != nil {
		return []byte{}, contentType, err
	} else {
		return data, contentType, nil
	}
}

func encodeImage(img image.Image) ([]byte, string, error) {
	var buffer bytes.Buffer

	err := jpeg.Encode(&buffer, img, &jpeg.Options{Quality: config.JPEGQuality})

	if err != nil {
		return nil, "", err
	}

	contentType := "image/jpeg"

	return buffer.Bytes(), contentType, nil
}

func parseImage(data []byte) (image.Image, error) {
	img, _, err := image.Decode(bytes.NewReader(data))

	if err != nil {
		return nil, err
	}

	return img, err
}
