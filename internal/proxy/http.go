package proxy

import (
	"io"
	"log"
	"net/http"

	"github.com/pinting/data-saver-proxy/internal/transform"
)

func (s *Server) HandleHTTP(w http.ResponseWriter, r *http.Request) {
	normalizeURL(r)

	resp, err := s.client.Do(r)

	if err != nil {
		log.Printf("Error at HTTP handling: %v", err)
		http.Error(w, err.Error(), http.StatusServiceUnavailable)

		return
	}

	defer resp.Body.Close()

	transform.Transform(resp, r)

	copyHeaders(w.Header(), resp.Header)
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}
