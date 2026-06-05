# HTTP From TCP

A from-scratch HTTP/1.1 learning project in Go. It starts at raw TCP sockets and builds request parsing, headers, response writing, chunked transfer encoding, trailers, and a tiny demo server without relying on Go's `net/http` server stack.

## Highlights

- TCP listener that accepts concurrent connections
- Incremental HTTP request parser for request lines, headers, and bodies
- Case-insensitive header storage with duplicate header merging
- Response writer with status lines, headers, bodies, chunked bodies, and trailers
- Demo HTTP server with static responses, MP4 streaming, and an `/httpbin` proxy route
- Focused tests around parser and header behavior

## Tech Stack

- Go
- TCP sockets
- HTTP/1.1
- `testify` for assertions

## Running Locally

Run the demo HTTP server:

```sh
go run ./cmd/httpserver
```

Then try:

```sh
curl -i http://localhost:42069/
curl -i http://localhost:42069/yourproblem
curl -i http://localhost:42069/httpbin/get
```

Other entry points:

```sh
go run ./cmd/tcplistener
go run ./cmd/udpsender
```

## Tests

```sh
go test ./...
```
