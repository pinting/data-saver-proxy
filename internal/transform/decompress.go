package transform

import (
	"bytes"
	"compress/gzip"
	"io"

	"github.com/andybalholm/brotli"
	"github.com/klauspost/compress/zstd"
)

func decompress(data []byte, encoding Encoding) ([]byte, error) {
	switch encoding {
	case EncodingGzip:
		return decompressGzip(data)
	case EncodingBrotli:
		return decompressBrotli(data)
	case EncodingZstd:
		return decompressZstd(data)
	default:
		return data, nil
	}
}

func decompressGzip(data []byte) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(data))

	if err != nil {
		return nil, err
	}

	defer reader.Close()

	return io.ReadAll(reader)
}

func decompressBrotli(data []byte) ([]byte, error) {
	reader := brotli.NewReader(bytes.NewReader(data))

	return io.ReadAll(reader)
}

func decompressZstd(data []byte) ([]byte, error) {
	reader, err := zstd.NewReader(bytes.NewReader(data))

	if err != nil {
		return nil, err
	}

	defer reader.Close()

	return io.ReadAll(reader)
}
