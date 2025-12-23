package transform

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/pinting/data-saver-proxy/internal/config"
)

func transform(resp *http.Response, req *http.Request) ([]byte, int, string, Encoding) {
	data, statusCode, contentType, err := readResponseBody(resp)

	if err != nil {
		log.Printf("Failed to read response: %v", err)

		return []byte{}, statusCode, contentType, ""
	}

	if len(data) == 0 {
		return []byte{}, statusCode, contentType, ""
	}

	var upstreamEncoding Encoding

	upstreamEncodings := getContentEncodings(resp)

	if len(upstreamEncodings) > 0 {
		upstreamEncoding = upstreamEncodings[0]
	}

	data, err = decompress(data, upstreamEncoding)

	if err != nil {
		log.Printf("Failed to decompress upstream response: %v", err)

		return []byte{}, http.StatusInternalServerError, contentType, ""
	}

	mimeType := http.DetectContentType(data)

	switch {
	case strings.HasPrefix(mimeType, "image"):
		data, contentType, err = compressImage(data, contentType)

		if err != nil {
			log.Printf("Failed to compress image: %v", err)

			return data, http.StatusConflict, contentType, ""
		}
	case strings.HasPrefix(mimeType, "font"):
		fallthrough
	case strings.HasPrefix(mimeType, "text"):
		fallthrough
	case mimeType == "application/javascript":
		fallthrough
	case mimeType == "application/xml":
		fallthrough
	case mimeType == "application/json":
		// Continue
	default:
		return []byte{}, http.StatusConflict, contentType, ""
	}

	var downstreamEncoding Encoding

	encodings := getAcceptEncodings(req)
	data, downstreamEncoding, err = compress(data, encodings)

	if len(data) > config.RespSizeLimit {
		log.Printf("Response (%d) is over the limit (%d)", len(data), config.RespSizeLimit)

		return []byte{}, http.StatusConflict, contentType, ""
	}

	return data, statusCode, contentType, downstreamEncoding
}

func Transform(resp *http.Response, req *http.Request) {
	data, statusCode, contentType, encoding := transform(resp, req)

	resp.Header.Del("Content-Encoding")

	if encoding != EncodingNone {
		resp.Header.Set("Content-Encoding", string(encoding))
	}

	resp.Header.Set("Content-Type", contentType)
	resp.Header.Set("Content-Length", fmt.Sprintf("%d", len(data)))

	resp.StatusCode = statusCode
	resp.ContentLength = int64(len(data))
	resp.Body = io.NopCloser(bytes.NewReader(data))
}
