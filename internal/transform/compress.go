package transform

import (
	"bytes"
	"compress/gzip"
	"slices"

	"github.com/andybalholm/brotli"
	"github.com/klauspost/compress/zstd"
)

type Encoding string

const (
	EncodingNone   Encoding = ""
	EncodingGzip   Encoding = "gzip"
	EncodingBrotli Encoding = "br"
	EncodingZstd   Encoding = "ztsd"
)

func compress(data []byte, encodings []Encoding) ([]byte, Encoding, error) {
	switch {
	case slices.Contains(encodings, EncodingBrotli):
		return compressBrotli(data)
	case slices.Contains(encodings, EncodingGzip):
		return compressGzip(data)
	case slices.Contains(encodings, EncodingZstd):
		return compressZstd(data)
	default:
		return data, EncodingNone, nil
	}
}

func compressGzip(data []byte) ([]byte, Encoding, error) {
	var buf bytes.Buffer
	writer := gzip.NewWriter(&buf)

	_, err := writer.Write(data)

	if err != nil {
		writer.Close()
		return nil, EncodingGzip, err
	}

	err = writer.Close()

	if err != nil {
		return nil, EncodingGzip, err
	}

	return buf.Bytes(), EncodingGzip, nil
}

func compressBrotli(data []byte) ([]byte, Encoding, error) {
	var buf bytes.Buffer
	writer := brotli.NewWriterLevel(&buf, brotli.BestCompression)

	_, err := writer.Write(data)

	if err != nil {
		writer.Close()
		return nil, EncodingBrotli, err
	}

	err = writer.Close()

	if err != nil {
		return nil, EncodingBrotli, err
	}

	return buf.Bytes(), EncodingBrotli, nil
}

func compressZstd(data []byte) ([]byte, Encoding, error) {
	var buf bytes.Buffer
	writer, err := zstd.NewWriter(&buf, zstd.WithEncoderLevel(zstd.SpeedBestCompression))

	if err != nil {
		return nil, EncodingZstd, err
	}

	_, err = writer.Write(data)

	if err != nil {
		writer.Close()
		return nil, EncodingZstd, err
	}

	err = writer.Close()

	if err != nil {
		return nil, EncodingZstd, err
	}

	return buf.Bytes(), EncodingZstd, nil
}
