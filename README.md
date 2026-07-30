# Device Agent

A lightweight Go-based device management service for embedded Linux systems. The device agent exposes an HTTP API for managing and monitoring the device.

## Requirements

* Go 1.24 or newer
* Git

Verify your Go installation:

```bash
go version
```

---

# Building for the Host PC

Clone the repository:

```bash
git clone <repository-url>
cd device-agent
```

Build the application:

```bash
go build -o build/device-agent .
```

Run it:

```bash
./build/device-agent
```

---

# Cross-Compiling for rv1103

Configure the Go environment for cross-compilation.

Example:

```bash
export GOOS=linux
export GOARCH=arm
export GOARM=7
export CGO_ENABLED=0
```

Build the binary:

```bash
go build -ldflags="-s -w" -o build/device-agent .
```

Alternatively, in a single command:

```bash
GOOS=linux \
GOARCH=arm \
GOARM=7 \
CGO_ENABLED=0 \
go build -ldflags="-s -w" \
-o build/device-agent .
```

---

# Project Structure

```
device-agent/
├── build/
├── go.mod
├── go.sum
├── main.go
└── README.md
```
