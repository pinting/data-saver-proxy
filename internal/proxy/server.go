package proxy

import (
	"log"
	"net/http"
	"time"

	"github.com/pinting/data-saver-proxy/internal/cert"
)

type Server struct {
	client      *http.Client
	certManager *cert.Manager
}

func NewServer(certManager *cert.Manager) *Server {
	return &Server{
		client:      createHTTPClient(),
		certManager: certManager,
	}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	log.Printf("%s %s %s", r.Method, r.Host, r.URL)

	if r.Method == http.MethodConnect {
		s.HandleHTTPS(w, r)
	} else {
		s.HandleHTTP(w, r)
	}
}

func createHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 30 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}
