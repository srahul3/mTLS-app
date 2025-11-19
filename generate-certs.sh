#!/bin/bash

# Create certs directory
mkdir -p certs

# Generate CA private key
openssl genrsa -out certs/ca-key.pem 4096

# Generate CA certificate
openssl req -new -x509 -days 365 -key certs/ca-key.pem -out certs/ca-cert.pem \
    -subj "/C=US/ST=CA/L=San Francisco/O=MyOrg/CN=MyCA"

# Generate server (bar) private key
openssl genrsa -out certs/bar-key.pem 4096

# Generate server (bar) CSR
openssl req -new -key certs/bar-key.pem -out certs/bar-csr.pem \
    -subj "/C=US/ST=CA/L=San Francisco/O=MyOrg/CN=localhost"

# Sign server certificate with CA
openssl x509 -req -days 365 -in certs/bar-csr.pem -CA certs/ca-cert.pem \
    -CAkey certs/ca-key.pem -CAcreateserial -out certs/bar-cert.pem \
    -extfile <(printf "subjectAltName=DNS:localhost,IP:127.0.0.1")

# Generate client (foo) private key
openssl genrsa -out certs/foo-key.pem 4096

# Generate client (foo) CSR
openssl req -new -key certs/foo-key.pem -out certs/foo-csr.pem \
    -subj "/C=US/ST=CA/L=San Francisco/O=MyOrg/CN=foo-client"

# Sign client certificate with CA
openssl x509 -req -days 365 -in certs/foo-csr.pem -CA certs/ca-cert.pem \
    -CAkey certs/ca-key.pem -CAcreateserial -out certs/foo-cert.pem

# Clean up CSR files
rm certs/bar-csr.pem certs/foo-csr.pem

echo "Certificates generated successfully in certs/ directory"

