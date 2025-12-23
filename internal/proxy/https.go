package proxy

import (
	"bufio"
	"bytes"
	"crypto/tls"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"

	"github.com/pinting/data-saver-proxy/internal/transform"
	"github.com/pinting/data-saver-proxy/internal/util"
)

func (s *Server) HandleHTTPS(w http.ResponseWriter, r *http.Request) {
	clientConn, err := hijackConnection(w)

	if err != nil {
		log.Printf("Error hijacking connection: %v", err)
		http.Error(w, err.Error(), http.StatusServiceUnavailable)

		return
	}

	defer clientConn.Close()

	if err := sendConnectResponse(clientConn); err != nil {
		log.Printf("Error sending CONNECT response: %v", err)

		return
	}

	host := util.DefaultPort(r.Host, "443")
	hostname := getHostname(host)
	cert, err := s.certManager.GetCertificate(hostname)

	if err != nil {
		log.Printf("Error generating certificate for %s: %v", hostname, err)

		return
	}

	cfg := &tls.Config{
		Certificates: []tls.Certificate{*cert},
	}

	tlsConn := tls.Server(clientConn, cfg)

	defer tlsConn.Close()

	if err := tlsConn.Handshake(); err != nil {
		log.Printf("TLS handshake error with client for %s: %v", hostname, err)

		return
	}

	loop(tlsConn, host, s.client)
}

func loop(conn *tls.Conn, host string, client *http.Client) error {
	reader := bufio.NewReader(conn)

	for {
		done, err := cycle(conn, host, client, reader)

		if err != nil {
			return err
		}

		if done {
			return nil
		}
	}
}

func cycle(conn *tls.Conn, host string, client *http.Client, reader *bufio.Reader) (bool, error) {
	req, err := http.ReadRequest(reader)

	if err != nil {
		if err != io.EOF {
			log.Printf("Failed reading request from client: %v", err)
		}

		return true, err
	}

	normalizeRequestURL(req, host)

	log.Printf("Intercepted: %s %s", req.Method, req.URL.String())

	resp, err := client.Do(req)

	if err != nil {
		log.Printf("Failed forwarding request: %v", err)

		resp = &http.Response{
			StatusCode: http.StatusBadGateway,
			Body:       io.NopCloser(bytes.NewReader([]byte{})),
			Header:     http.Header{},
		}
	} else {
		transform.Transform(resp, req)
	}

	if err := resp.Write(conn); err != nil {
		log.Printf("Failed writing response to client: %v", err)

		if err := resp.Body.Close(); err != nil {
			log.Printf("Failed to close response body: %v", err)
		}

		return true, err
	}

	if err := resp.Body.Close(); err != nil {
		log.Printf("Failed to close response body: %v", err)
	}

	if req.Close || resp.Close {
		return true, nil
	}

	return false, nil
}

func normalizeRequestURL(req *http.Request, host string) {
	if req.URL.Scheme == "" {
		req.URL.Scheme = "https"
	}

	if req.URL.Host == "" {
		req.URL.Host = host
	}

	req.RequestURI = ""
}

func hijackConnection(w http.ResponseWriter) (net.Conn, error) {
	hijacker, ok := w.(http.Hijacker)

	if !ok {
		return nil, fmt.Errorf("hijacking not supported")
	}

	conn, _, err := hijacker.Hijack()

	if err != nil {
		return nil, fmt.Errorf("hijack failed: %w", err)
	}

	return conn, nil
}

func sendConnectResponse(conn net.Conn) error {
	_, err := conn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n"))

	return err
}
