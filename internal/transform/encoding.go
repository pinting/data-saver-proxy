package transform

type Encoding string

const (
	EncodingNone   Encoding = ""
	EncodingGzip   Encoding = "gzip"
	EncodingBrotli Encoding = "br"
	EncodingZstd   Encoding = "ztsd"
)
