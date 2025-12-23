package cert

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"

	"github.com/pinting/data-saver-proxy/internal/util"
)

func FetchRemoteCertificate(host string) (*x509.Certificate, error) {
	addr := util.DefaultPort(host, "443")
	conn, err := tls.Dial("tcp", addr, &tls.Config{
		InsecureSkipVerify: true,
	})

	if err != nil {
		return nil, err
	}

	defer conn.Close()

	certs := conn.ConnectionState().PeerCertificates

	if len(certs) == 0 {
		return nil, fmt.Errorf("no certificates received")
	}

	return certs[0], nil
}
