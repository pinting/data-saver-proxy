package transform

import (
	"bytes"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"

	"github.com/pinting/data-saver-proxy/internal/config"
)

func readResponseBody(resp *http.Response) ([]byte, int, string, error) {
	maxSize := int64(config.BufferSize + 1)
	buffer := &bytes.Buffer{}
	n, err := io.CopyN(buffer, resp.Body, maxSize)

	resp.Body.Close()

	contentType := resp.Header.Get("Content-Type")

	if err != nil && err != io.EOF {
		return nil, http.StatusBadGateway, contentType, fmt.Errorf("error reading upstream: %v", err)
	}

	if n > maxSize {
		return nil, http.StatusRequestEntityTooLarge, contentType, fmt.Errorf("upstream response too large")
	}

	return buffer.Bytes(), resp.StatusCode, contentType, nil
}

func getAcceptEncodings(req *http.Request) []Encoding {
	header := req.Header.Get("Accept-Encoding")

	if header == "" {
		return []Encoding{}
	}

	rawEncodings := strings.Split(header, ",")
	encodings := make([]Encoding, len(rawEncodings))

	for i := range rawEncodings {
		encodings[i] = Encoding(strings.TrimSpace(rawEncodings[i]))
	}

	return encodings
}

func getContentEncodings(resp *http.Response) []Encoding {
	header := resp.Header.Get("Content-Encoding")

	if header == "" {
		return []Encoding{}
	}

	rawEncodings := strings.Split(header, ",")
	encodings := make([]Encoding, len(rawEncodings))

	for i := range rawEncodings {
		encodings[i] = Encoding(strings.TrimSpace(rawEncodings[i]))
	}

	return encodings
}

func detectDataType(data []byte) string {
	contentType := http.DetectContentType(data)
	mediaType, _, err := mime.ParseMediaType(contentType)

	if err != nil {
		return contentType
	}

	return mediaType
}
