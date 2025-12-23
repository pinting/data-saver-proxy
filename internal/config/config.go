package config

import "flag"

var ListenAddr string
var CACertPath string
var CAKeyPath string
var BufferSize int
var JPEGQuality int
var RespSizeLimit int

func Load() {
	flag.StringVar(&ListenAddr, "addr", ":8080", "HTTP proxy listen address")
	flag.StringVar(&CACertPath, "cert", "./certs/cert.pem", "CA certificate file (for intercepting HTTPS)")
	flag.StringVar(&CAKeyPath, "key", "./certs/key.pem", "CA private key file (for intercepting HTTPS)")
	flag.IntVar(&BufferSize, "buffer", 5*1024*1024, "Maximum buffer size in bytes for response processing (default: 5 MB)")
	flag.IntVar(&JPEGQuality, "quality", 15, "JPEG quality between 1 and 100 (default: 1)")
	flag.IntVar(&RespSizeLimit, "limit", 512*1024, "Maximum processed response size (default: 512 KB)")

	flag.Parse()
}
