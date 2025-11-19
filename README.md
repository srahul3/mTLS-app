# mTLS-app

A demonstration of mutual TLS (mTLS) authentication between two Go microservices using X.509 certificates signed by a Certificate Authority.

## Architecture

- **Foo Service**: HTTP server on port 8080 with endpoint `/foo` that calls the Bar service
- **Bar Service**: HTTPS server on port 8443 with endpoint `/bar` protected by mTLS
- **Communication**: Foo → Bar using mTLS with client certificate authentication

## Prerequisites

- Go 1.21 or later
- OpenSSL

## Setup

### 1. Generate Certificates

Generate the CA, server, and client certificates:

```bash
chmod +x generate-certs.sh
./generate-certs.sh
```

This creates:
- `certs/ca-cert.pem` and `certs/ca-key.pem` - Certificate Authority
- `certs/bar-cert.pem` and `certs/bar-key.pem` - Server certificate for Bar service
- `certs/foo-cert.pem` and `certs/foo-key.pem` - Client certificate for Foo service

### 2. Run the Services

#### Option A: Run manually in separate terminals

Terminal 1 - Start Bar service:
```bash
cd bar
go run main.go
```

Terminal 2 - Start Foo service:
```bash
cd foo
go run main.go
```


Testing Security - Calling Bar without client cert:
```bash
curl https://localhost:8443/
curl: (60) SSL certificate problem: unable to get local issuer certificate
More details here: https://curl.se/docs/sslcerts.html

curl failed to verify the legitimacy of the server and therefore could not
establish a secure connection to it. To learn more about this situation and
how to fix it, please visit the web page mentioned above.
```

Foo service calling bar with proper certificate
```bash
~/git/mTLS-app git:[main] curl http://localhost:8080/foo | jq
  % Total    % Received % Xferd  Average Speed   Time    Time     Time  Current
                                 Dload  Upload   Total   Spent    Left  Speed
100   250  100   250    0     0   117k      0 --:--:-- --:--:-- --:--:--  122k
{
  "message": "Hello from Foo service!",
  "timestamp": "2025-11-19T16:36:02.185627+05:30",
  "service": "foo",
  "bar_response": {
    "message": "Hello from Bar service! Client authenticated: foo-client",
    "service": "bar",
    "timestamp": "2025-11-19T16:36:02.186006+05:30"
  }
}
```

### Test the Bar endpoint directly with mTLS:

```bash
curl --cacert certs/ca-cert.pem \
     --cert certs/foo-cert.pem \
     --key certs/foo-key.pem \
     https://localhost:8443/bar
     
{"message":"Hello from Bar service! Client authenticated: foo-client","timestamp":"2025-11-19T16:37:21.733061+05:30","service":"bar"}
```

## How mTLS Works in This Demo

1. **Certificate Generation**: 
   - A CA is created to sign both server and client certificates
   - Bar service gets a server certificate signed by the CA
   - Foo service gets a client certificate signed by the CA

2. **Server Side (Bar)**:
   - Configured with `tls.RequireAndVerifyClientCert`
   - Validates client certificates against the CA
   - Only accepts connections from clients with valid certificates

3. **Client Side (Foo)**:
   - Presents its client certificate when connecting to Bar
   - Verifies Bar's server certificate against the CA
   - Establishes encrypted, mutually authenticated connection

## Project Structure

```
mTLS-app/
├── README.md
├── go.mod
├── generate-certs.sh       # Script to generate certificates
├── run-services.sh         # Helper script to run both services
├── certs/                  # Generated certificates (created by script)
├── foo/
│   └── main.go            # Foo service (client)
└── bar/
    └── main.go            # Bar service (server)
```

## Security Features

- ✅ Mutual TLS authentication
- ✅ Certificate-based client authentication
- ✅ Encrypted communication
- ✅ CA-signed certificates
- ✅ TLS 1.2 minimum version
- ✅ Certificate verification on both sides
