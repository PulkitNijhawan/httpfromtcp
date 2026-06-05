package main

import (
	"fmt"
	"net"
	"github.com/PulkitNijhawan/httpfromtcp/internal/request"
)

func main(){
	ln, err := net.Listen("tcp", ":42069")
	if err != nil {
		fmt.Printf("tcp server err: %v\n", err)
		return
	}
	defer ln.Close()
	for {
		conn, err := ln.Accept()
		if err != nil {
			fmt.Printf("tcp server acceptance err: %v\n", err)
			return
		}
		req, err := request.RequestFromReader(conn)
		if err != nil {
			fmt.Printf("req parse err: %v\n", err)
			conn.Close()
			continue
		}
		fmt.Println("Request line:")
        fmt.Printf("- Method: %s\n", req.RequestLine.Method)
        fmt.Printf("- Target: %s\n", req.RequestLine.RequestTarget)
        fmt.Printf("- Version: %s\n", req.RequestLine.HttpVersion)

        fmt.Println("Headers:")
        if len(req.Headers) == 0 {
            fmt.Println("  (none)")
        } else {
            for key, value := range req.Headers {
                fmt.Printf("- %s: %s\n", key, value)
            }
        }

		fmt.Println("Body:")
		fmt.Print(string(req.Body))
	}
}
