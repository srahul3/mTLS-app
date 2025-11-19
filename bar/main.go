package main

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

type BarResponse struct {
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
	Service   string    `json:"service"`
}

func barHandler(w http.ResponseWriter, r *http.Request) {
	// Get client certificate info
	var clientCN string
	if r.TLS != nil && len(r.TLS.PeerCertificates) > 0 {
		clientCN = r.TLS.PeerCertificates[0].Subject.CommonName
	}

	log.Printf("Received request to /bar from client: %s", clientCN)

	response := BarResponse{
		Message:   fmt.Sprintf("Hello from Bar service! Client authenticated: %s", clientCN),
		Timestamp: time.Now(),
		Service:   "bar",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	// Load CA certificate
	caCert, err := os.ReadFile("../certs/ca-cert.pem")
	if err != nil {
		log.Fatalf("Failed to read CA certificate: %v", err)
	}

	caCertPool := x509.NewCertPool()
	if !caCertPool.AppendCertsFromPEM(caCert) {
		log.Fatal("Failed to append CA certificate")
	}

	// Load server certificate and key
	serverCert, err := tls.LoadX509KeyPair("../certs/bar-cert.pem", "../certs/bar-key.pem")
	if err != nil {
		log.Fatalf("Failed to load server certificate: %v", err)
	}

	// Configure TLS
	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{serverCert},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    caCertPool,
		MinVersion:   tls.VersionTLS12,
	}

	// Setup HTTP server
	mux := http.NewServeMux()
	mux.HandleFunc("/bar", barHandler)

	server := &http.Server{
		Addr:      ":8443",
		Handler:   mux,
		TLSConfig: tlsConfig,
	}

	log.Println("Bar service starting on https://localhost:8443")
	log.Println("Endpoint available: /bar")
	log.Fatal(server.ListenAndServeTLS("", ""))
}
