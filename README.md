# data-saver-proxy

After my departure from Nokia, I decided to live a quiet life and switched to a prepaid mobile plan to save on expenses. I figured browsing the web would drastically consume the little bandwidth I have, so decided to engineer a proxy server which reencodes images and compresses data.

```
go build .
./data-saver-proxy --help

Usage of ./data-saver-proxy:
  -addr string
    	HTTP proxy listen address (default ":8080")
  -buffer int
    	Maximum buffer size in bytes for response processing (default: 5 MB) (default 5242880)
  -cert string
    	CA certificate file (for intercepting HTTPS) (default "./certs/cert.pem")
  -filters string
    	Filter options (default "./filters.json")
  -key string
    	CA private key file (for intercepting HTTPS) (default "./certs/key.pem")
  -limit int
    	Maximum processed response size (default: 512 KB) (default 524288)
  -quality int
    	JPEG quality between 1 and 100 (default: 1) (default 15)
```