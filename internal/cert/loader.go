package cert

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
)

func LoadCA(certPath, keyPath string) (*x509.Certificate, *rsa.PrivateKey, error) {
	cert, err := loadCertificate(certPath)

	if err != nil {
		return nil, nil, fmt.Errorf("failed to load certificate: %w", err)
	}

	key, err := loadPrivateKey(keyPath)

	if err != nil {
		return nil, nil, fmt.Errorf("failed to load private key: %w", err)
	}

	return cert, key, nil
}

func loadCertificate(path string) (*x509.Certificate, error) {
	data, err := os.ReadFile(path)

	if err != nil {
		return nil, err
	}

	return decodeCertificate(data)
}

func loadPrivateKey(path string) (*rsa.PrivateKey, error) {
	data, err := os.ReadFile(path)

	if err != nil {
		return nil, err
	}

	return decodeKey(data)
}

func decodeCertificate(data []byte) (*x509.Certificate, error) {
	block, _ := pem.Decode(data)

	if block == nil {
		return nil, fmt.Errorf("failed to decode certificate PEM")
	}

	return x509.ParseCertificate(block.Bytes)
}

func decodeKey(data []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(data)

	if block == nil {
		return nil, fmt.Errorf("failed to decode key PEM")
	}

	if key, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		result, ok := key.(*rsa.PrivateKey)

		if !ok {
			return nil, fmt.Errorf("key is not RSA private key")
		}

		return result, nil
	}

	return x509.ParsePKCS1PrivateKey(block.Bytes)
}
