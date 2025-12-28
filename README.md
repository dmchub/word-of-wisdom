# Word of Wisdom TCP Server

A TCP server protected from DDoS attacks using Proof of Work (Hashcash algorithm) that delivers programming wisdom quotes to clients who complete the challenge.

## Table of Contents

- [Overview](#overview)
- [Features](#features)
- [Architecture](#architecture)
- [Proof of Work Algorithm](#proof-of-work-algorithm)
- [Getting Started](#getting-started)
- [Configuration](#configuration)
- [Usage](#usage)
- [Project Structure](#project-structure)
- [Docker Support](#docker-support)
- [Development](#development)

## Overview

This project implements a TCP server that protects itself from DDoS attacks using a challenge-response Proof of Work protocol. Clients must solve a computational puzzle before receiving a wisdom quote from the server.

**Task Requirements:**
- TCP server protected from DDoS attacks with Proof of Work
- Challenge-response protocol implementation
- Sends programming wisdom quotes after PoW verification
- Docker support for both server and client

## Features

- **DDoS Protection**: Hashcash-based Proof of Work requiring exponential client computation
- **Clean Architecture**: Separation of concerns with clear layer boundaries
- **Efficient Protocol**: Binary message format with length prefixes
- **Configurable Difficulty**: Adjustable PoW complexity (1-24 bits)
- **Graceful Shutdown**: Context-based cancellation with proper cleanup
- **Structured Logging**: Zap logger with configurable levels
- **Environment Config**: 12-factor app configuration via environment variables
- **Docker Ready**: Multi-stage builds with minimal Alpine images
- **20 Wisdom Quotes**: Programming quotes from industry legends

## Architecture

The project follows [Clean Architecture](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html) principles:

```
┌─────────────────────────────────────────────────────┐
│                   cmd (Entry Points)                 │
│              server/main.go  client/main.go          │
└───────────────────────┬─────────────────────────────┘
                        │
┌───────────────────────▼─────────────────────────────┐
│                 internal/app (Application)           │
│              Wires dependencies together             │
└───────────────────────┬─────────────────────────────┘
                        │
┌───────────────────────▼─────────────────────────────┐
│              internal/usecase (Business Logic)       │
│           Server and Client protocol handlers        │
└──────┬──────────────────────────────────────┬───────┘
       │                                      │
┌──────▼────────┐                    ┌───────▼────────┐
│  pkg (Tools)  │                    │   internal/    │
│  - pow        │                    │   repository   │
│  - logger     │                    │   (Data Layer) │
└───────────────┘                    └────────────────┘
```

## Proof of Work Algorithm

**Algorithm**: Hashcash (used in Bitcoin and email spam prevention)

**How it works:**

1. **Challenge Generation** (Server - O(1)):
   ```
   challenge = [target difficulty (8 bytes)][random data (8 bytes)]
   ```

2. **Solution Search** (Client - O(2^n)):
   ```
   Find nonce where: SHA256(challenge + nonce) < target
   ```

3. **Verification** (Server - O(1)):
   ```
   Verify: SHA256(challenge + nonce) < target
   ```

**Why Hashcash?**

- **Asymmetric Cost**: Server verification is cheap (one hash), client solving is expensive (many hashes)
- **Adjustable Difficulty**: Complexity can be tuned from 1-24 bits
- **Proven Algorithm**: Used in Bitcoin mining and email spam prevention
- **DDoS Resistant**: Attackers must perform significant computation per request

📖 **[Read detailed algorithm selection rationale →](docs/POW_ALGORITHM_CHOICE.md)**

**Complexity Examples:**
- Difficulty 10: ~1,024 hash attempts (< 1ms)
- Difficulty 15: ~32,768 hash attempts (~10ms)
- Difficulty 20: ~1,048,576 hash attempts (~300ms)
- Difficulty 24: ~16,777,216 hash attempts (~5 seconds)

## Getting Started

### Prerequisites

- **Go 1.21+** (for local development)
- **Docker** (for containerized deployment)
- **Make** (optional, for convenience commands)

### Quick Start with Docker

```bash
# Clone the repository
git clone <repository-url>
cd word-of-wisdom

# Run with docker-compose (easiest)
docker-compose up

# Or build and run separately
docker build -t wow-server -f .deploy/Dockerfile.server .
docker build -t wow-client -f .deploy/Dockerfile.client .

docker run -p 8000:8000 wow-server
docker run -e SERVER_ADDR=host.docker.internal:8000 wow-client
```

### Local Development

```bash
# Install dependencies
go mod download

# Run server (terminal 1)
go run cmd/server/main.go

# Run client (terminal 2)
go run cmd/client/main.go
```

### Using Makefile

```bash
# Show available commands
make help

# Run with docker-compose
make run-compose

# Run server only
make run-server

# Run client only
make run-client

# Download dependencies
make deps

# Run tests
make test
```

## Configuration

Configuration is done via environment variables (see `env.example`):

### Server Configuration

```bash
SERVER_ADDR=0.0.0.0:8000          # Listen address
SERVER_KEEP_ALIVE=15s              # TCP keep-alive duration
SERVER_DEADLINE=10s                # Connection deadline
POW_COMPLEXITY=20                  # PoW difficulty (1-24 bits)
LOGGER_LEVEL=debug                 # Log level (debug/info/warn/error)
```

### Client Configuration

```bash
SERVER_ADDR=127.0.0.1:8000         # Server address
CLIENT_REQUEST_COUNT=100           # Number of quotes to request
CLIENT_KEEP_ALIVE=15s              # TCP keep-alive duration
POW_COMPLEXITY=20                  # Must match server complexity
LOGGER_LEVEL=debug                 # Log level
```

## Usage

### Protocol Flow

1. **Client** connects to server
2. **Client** sends challenge request
3. **Server** generates and sends PoW challenge (16 bytes)
4. **Client** solves the challenge (finds valid nonce)
5. **Client** sends solution (8 bytes)
6. **Server** verifies solution
7. **Server** sends wisdom quote (if valid) or error

### Example Output

**Server:**
```
2024-12-28T14:00:00.000Z	INFO	server	server started on port 0.0.0.0:8000
2024-12-28T14:00:05.123Z	DEBUG	server	client connected
2024-12-28T14:00:05.456Z	INFO	server	valid PoW solution received
```

**Client:**
```
2024-12-28T14:00:05.124Z	INFO	client	connecting to server
2024-12-28T14:00:05.455Z	INFO	client	"Talk is cheap. Show me the code." - Linus Torvalds
```

## Project Structure

```
word-of-wisdom/
├── cmd/                          # Application entry points
│   ├── server/main.go           # Server executable
│   └── client/main.go           # Client executable
├── config/                       # Configuration
│   └── config.go                # Environment-based config
├── internal/                     # Private application code
│   ├── app/                     # Application layer (DI)
│   │   ├── server.go
│   │   └── client.go
│   ├── usecase/                 # Business logic
│   │   ├── server.go            # Server protocol handler
│   │   └── client.go            # Client protocol handler
│   └── repository/              # Data layer
│       ├── repository.go        # Interfaces
│       └── file/
│           ├── quote.go         # Quote repository
│           └── quotes.txt       # Embedded quotes
├── pkg/                         # Public reusable packages
│   ├── pow/                     # Proof of Work
│   │   ├── manager.go           # PoW interfaces
│   │   └── hashcash/
│   │       └── hash.go          # Hashcash implementation
│   └── logger/                  # Logging
│       ├── manager.go           # Logger interface
│       └── zap/
│           └── client.go        # Zap implementation
├── utils/                       # Helper functions
│   └── helper.go                # Message encoding/decoding
├── .deploy/                     # Docker configuration
│   ├── Dockerfile.server
│   └── Dockerfile.client
├── docker-compose.yaml          # Orchestration
├── Makefile                     # Build automation
├── env.example                  # Configuration template
├── go.mod                       # Go module
└── README.md                    # This file
```

## Docker Support

### Multi-stage Builds

Both server and client use multi-stage Docker builds:

1. **Builder stage**: Compile Go binary in golang:alpine
2. **Runtime stage**: Copy binary to minimal alpine:latest

**Benefits:**
- Small image size (~15MB)
- Fast builds with layer caching
- Secure minimal runtime

### Docker Compose

```yaml
services:
  server:
    build: .deploy/Dockerfile.server
    ports: 8000:8000

  client:
    build: .deploy/Dockerfile.client
    environment:
      - SERVER_ADDR=server:8000
    depends_on:
      - server
```

## Development

### Running Tests

The project includes comprehensive unit tests and integration tests.

```bash
# Run all tests (unit + integration)
go test ./... -timeout 60s

# Run with coverage
go test -v -cover ./... -timeout 60s

# Run with Docker
docker build -f Dockerfile.test -t wow-test .
docker run --rm wow-test

# Run only unit tests
go test -v ./pkg/... ./config/

# Run only integration tests
go test -v ./test/integration/
```

**Test Coverage:**

**Unit Tests:**
- **PoW Hashcash**: 96.8% coverage
  - NewPOW validation (complexity bounds)
  - Challenge generation and randomness
  - Solution verification (valid/invalid cases)
  - Solve function with multiple complexities
  - Hash functions and comparisons
  - Full cycle tests (generate → solve → verify)
  - Concurrent challenge generation
  - Benchmarks for performance testing

- **Config Package**: 66.7% coverage
  - Server and client configuration
  - Environment variable parsing
  - Default values
  - Logger and PoW configuration
  - Context handling

**Integration Tests** (test/integration/):
- **Server-Client Flow**: Full end-to-end testing
  - Successful quote retrieval
  - Multiple concurrent clients (5 simultaneous)
  - Invalid solution rejection
  - Connection timeout handling
  - Different PoW complexities (4, 8, 12, 16 bits)
  - Graceful server shutdown
  - Quote randomness verification

### Code Quality

```bash
# Format code
go fmt ./...

# Vet code
go vet ./...

# Run linter (requires golangci-lint)
golangci-lint run
```

### Adding New Quotes

Edit `internal/repository/file/quotes.txt`:

```
"Your new wisdom quote here" - Author Name
```

The file is embedded at compile time using `//go:embed`.

## Resources

- [Proof of Work](https://en.wikipedia.org/wiki/Proof_of_work)
- [Hashcash](https://en.wikipedia.org/wiki/Hashcash)
- [Clean Architecture](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [12-Factor App](https://12factor.net/)
