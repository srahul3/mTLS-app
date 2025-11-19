package main

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

type FooResponse struct {
	Message     string      `json:"message"`
	Timestamp   time.Time   `json:"timestamp"`
	Service     string      `json:"service"`
	BarResponse interface{} `json:"bar_response,omitempty"`
	BarError    string      `json:"bar_error,omitempty"`
}

var httpClient *http.Client

func initHTTPClient() error {
	// Load CA certificate
	caCert, err := os.ReadFile("../certs/ca-cert.pem")
	if err != nil {
		return fmt.Errorf("failed to read CA certificate: %v", err)
	}

	caCertPool := x509.NewCertPool()
	if !caCertPool.AppendCertsFromPEM(caCert) {
		return fmt.Errorf("failed to append CA certificate")
	}

	// Load client certificate and key
	clientCert, err := tls.LoadX509KeyPair("../certs/foo-cert.pem", "../certs/foo-key.pem")
	if err != nil {
		return fmt.Errorf("failed to load client certificate: %v", err)
	}

	// Configure TLS
	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{clientCert},
		RootCAs:      caCertPool,
		MinVersion:   tls.VersionTLS12,
	}

	httpClient = &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: tlsConfig,
		},
	}

	return nil
}

func callBarService() (interface{}, error) {
	resp, err := httpClient.Get("https://localhost:8443/bar")
	if err != nil {
		return nil, fmt.Errorf("failed to call bar service: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %v", err)
	}

	var barResponse interface{}
	if err := json.Unmarshal(body, &barResponse); err != nil {
		return nil, fmt.Errorf("failed to parse response: %v", err)
	}

	return barResponse, nil
}

func fooHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("Received request to /foo from %s", r.RemoteAddr)

	response := FooResponse{
		Message:   "Hello from Foo service!",
		Timestamp: time.Now(),
		Service:   "foo",
	}

	// Call bar service with mTLS
	barResponse, err := callBarService()
	if err != nil {
		log.Printf("Error calling bar service: %v", err)
		response.BarError = err.Error()
	} else {
		response.BarResponse = barResponse
		log.Println("Successfully called bar service via mTLS")
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	// Initialize HTTP client with mTLS
	if err := initHTTPClient(); err != nil {
		log.Fatalf("Failed to initialize HTTP client: %v", err)
	}

	// Setup HTTP server (non-TLS for simplicity, but could also be TLS)
	mux := http.NewServeMux()
	mux.HandleFunc("/foo", fooHandler)

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	log.Println("Foo service starting on http://localhost:8080")
	log.Println("Endpoint available: /foo")
	log.Println("This service will call Bar service via mTLS")
	log.Fatal(server.ListenAndServe())
}
