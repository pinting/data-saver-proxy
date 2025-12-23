package cert

import (
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"log"
	"time"
)

func (m *Manager) Generate(host string) (*tls.Certificate, error) {
	remote, err := FetchRemoteCertificate(host)

	if err != nil {
		log.Printf("Warning: Could not fetch real certificate for %s: %v", host, err)

		return m.generate(host)
	}

	log.Printf("Cloning certificate for %s (Subject: %s)", host, remote.Subject.CommonName)

	return m.clone(remote)
}

func (m *Manager) clone(cert *x509.Certificate) (*tls.Certificate, error) {
	template := createCloneTemplate(cert, m.ca.Subject)
	key, err := generateKey()

	if err != nil {
		return nil, err
	}

	data, err := signCertificate(template, m.ca, &key.PublicKey, m.caPrivKey)

	if err != nil {
		return nil, err
	}

	cloned := &tls.Certificate{
		Certificate: [][]byte{data},
		PrivateKey:  key,
	}

	return cloned, nil
}

func (m *Manager) generate(host string) (*tls.Certificate, error) {
	template := createNewTemplate(host)
	key, err := generateKey()

	if err != nil {
		return nil, err
	}

	data, err := signCertificate(template, m.ca, &key.PublicKey, m.caPrivKey)

	if err != nil {
		return nil, err
	}

	return &tls.Certificate{
		Certificate: [][]byte{data},
		PrivateKey:  key,
	}, nil
}

func createCloneTemplate(cert *x509.Certificate, caSubject pkix.Name) *x509.Certificate {
	serialNumber, _ := generateSerialNumber()

	return &x509.Certificate{
		SerialNumber:          serialNumber,
		Subject:               cert.Subject,
		Issuer:                caSubject,
		NotBefore:             time.Now().Add(-24 * time.Hour),
		NotAfter:              time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:              cert.KeyUsage,
		ExtKeyUsage:           cert.ExtKeyUsage,
		UnknownExtKeyUsage:    cert.UnknownExtKeyUsage,
		BasicConstraintsValid: cert.BasicConstraintsValid,
		IsCA:                  false,
		DNSNames:              cert.DNSNames,
		EmailAddresses:        cert.EmailAddresses,
		IPAddresses:           cert.IPAddresses,
		URIs:                  cert.URIs,
		SubjectKeyId:          cert.SubjectKeyId,
		PolicyIdentifiers:     cert.PolicyIdentifiers,
	}
}

func createNewTemplate(host string) *x509.Certificate {
	serialNumber, _ := generateSerialNumber()

	return &x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			CommonName:   host,
			Organization: []string{"Data Saver Proxy"},
		},
		DNSNames:    []string{host},
		NotBefore:   time.Now().Add(-24 * time.Hour),
		NotAfter:    time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:    x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
}

func signCertificate(template, ca *x509.Certificate, pub, priv interface{}) ([]byte, error) {
	return x509.CreateCertificate(rand.Reader, template, ca, pub, priv)
}
