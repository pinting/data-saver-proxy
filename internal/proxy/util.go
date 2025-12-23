package proxy

import (
	"net/http"
	"strings"
)

func copyHeaders(dst, src http.Header) {
	for key, values := range src {
		for _, value := range values {
			dst.Add(key, value)
		}
	}
}

func normalizeURL(r *http.Request) {
	if r.URL.Scheme == "" {
		r.URL.Scheme = "http"
	}

	if r.URL.Host == "" {
		r.URL.Host = r.Host
	}

	r.RequestURI = ""
}

func getHostname(host string) string {
	return strings.Split(host, ":")[0]
}
