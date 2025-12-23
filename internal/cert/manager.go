package cert

import (
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"sync"
)

type Manager struct {
	ca        *x509.Certificate
	caPrivKey *rsa.PrivateKey
	cache     map[string]*tls.Certificate
	mu        sync.RWMutex
}

func NewManager(caCertPath string, caKeyPath string) (*Manager, error) {
	caCert, caKey, err := LoadCA(caCertPath, caKeyPath)

	if err != nil {
		return nil, fmt.Errorf("failed to load CA: %w", err)
	}

	return &Manager{
		ca:        caCert,
		caPrivKey: caKey,
		cache:     make(map[string]*tls.Certificate),
	}, nil
}

func (m *Manager) GetCertificate(host string) (*tls.Certificate, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if cert, ok := m.cache[host]; ok {
		return cert, nil
	}

	cert, err := m.Generate(host)

	if err != nil {
		return nil, err
	}

	m.cache[host] = cert

	return cert, nil
}
