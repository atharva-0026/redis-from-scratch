# Build Your Own Redis (Go)

A Redis server implementation from scratch in Go, built to understand how Redis works under the hood — TCP networking, the RESP protocol, concurrency, and in-memory data storage.

## Features

- TCP server listening on port 6379
- Handles multiple concurrent client connections via goroutines
- Implements core Redis commands:
  - `PING`
  - `ECHO`
  - `SET` / `GET`
  - Key expiry via `PX` (milliseconds)
- Parses the RESP (Redis Serialization Protocol) wire format manually

## Running it

```bash
go run app/main.go
```

In another terminal:

```bash
redis-cli ping
redis-cli echo hello
redis-cli set foo bar
redis-cli get foo
redis-cli set foo bar px 100
```

## What I learned

- How TCP servers accept and handle connections
- The RESP protocol Redis uses to encode commands and replies
- Goroutines and mutexes for safe concurrent access to shared state
- Implementing expiry logic for keys

## Tech stack

Go, `net` package, goroutines, `sync.Mutex`
