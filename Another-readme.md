```go

// Package main is a utility to generate the necessary CA, server, and client certificates
// and keys for the mTLS communication between foo.go and bar.go.
package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"time"
)

const rsaBits = 2048

func check(err error) {
	if err != nil {
		panic(err)
	}
}

// createCert creates an RSA key and a signed certificate based on the template.
func createCert(caCert *x509.Certificate, caKey *rsa.PrivateKey, template *x509.Certificate, certPath, keyPath string, isCA bool) {
	// 1. Generate Private Key
	key, err := rsa.GenerateKey(rand.Reader, rsaBits)
	check(err)

	// 2. Create Certificate
	var parent *x509.Certificate
	var signingKey *rsa.PrivateKey

	if isCA {
		// If creating CA, it signs itself.
		parent = template
		signingKey = key
	} else {
		// If creating server/client, CA signs it.
		parent = caCert
		signingKey = caKey
	}

	certBytes, err := x509.CreateCertificate(rand.Reader, template, parent, &key.PublicKey, signingKey)
	check(err)

	// 3. Write Certificate to file
	certOut, err := os.Create(certPath)
	check(err)
	pem.Encode(certOut, &pem.Block{Type: "CERTIFICATE", Bytes: certBytes})
	certOut.Close()
	fmt.Printf("Generated certificate: %s\n", certPath)

	// 4. Write Private Key to file
	keyOut, err := os.OpenFile(keyPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	check(err)
	pem.Encode(keyOut, &pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	keyOut.Close()
	fmt.Printf("Generated key: %s\n", keyPath)
}

func main() {
	// --- 1. Create CA Certificate ---
	caTemplate := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			Organization: []string{"Example CA"},
			CommonName:   "mTLS CA",
		},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().AddDate(10, 0, 0), // Valid for 10 years
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}

	// The CA key must be generated first to sign itself.
	caKey, err := rsa.GenerateKey(rand.Reader, rsaBits)
	check(err)

	caCertBytes, err := x509.CreateCertificate(rand.Reader, &caTemplate, &caTemplate, &caKey.PublicKey, caKey)
	check(err)

	// Write CA Cert
	caCertOut, err := os.Create("ca.crt")
	check(err)
	pem.Encode(caCertOut, &pem.Block{Type: "CERTIFICATE", Bytes: caCertBytes})
	caCertOut.Close()
	fmt.Printf("\nGenerated CA certificate: ca.crt\n")

	// Parse CA Cert back for use in signing
	caCert, err := x509.ParseCertificate(caCertBytes)
	check(err)

	// --- 2. Create Server Certificate ---
	serverTemplate := x509.Certificate{
		SerialNumber: big.NewInt(2),
		Subject: pkix.Name{
			Organization: []string{"Server"},
			CommonName:   "localhost",
		},
		NotBefore:    time.Now(),
		NotAfter:     time.Now().AddDate(1, 0, 0),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     []string{"localhost"},
		IPAddresses:  []byte{127, 0, 0, 1},
	}
	createCert(caCert, caKey, &serverTemplate, "server.crt", "server.key", false)

	// --- 3. Create Client Certificate ---
	clientTemplate := x509.Certificate{
		SerialNumber: big.NewInt(3),
		Subject: pkix.Name{
			Organization: []string{"Client"},
			CommonName:   "mTLS-Client-Foo",
		},
		NotBefore:   time.Now(),
		NotAfter:    time.Now().AddDate(1, 0, 0),
		KeyUsage:    x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
	}
	createCert(caCert, caKey, &clientTemplate, "client.crt", "client.key", false)

	fmt.Println("\nAll certificates and keys generated successfully.")
	fmt.Println("You can now run 'go run bar.go' and 'go run foo.go'.")
}
```