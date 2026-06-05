package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"encoding/hex"
	"github.com/PulkitNijhawan/httpfromtcp/internal/request"
	"github.com/PulkitNijhawan/httpfromtcp/internal/response"
	"github.com/PulkitNijhawan/httpfromtcp/internal/server"
)

const port = 42069

func proxyHandler(w *response.Writer, req *request.Request) *server.HandlerError{
	proxyUrl := "https://httpbin.org" + strings.TrimPrefix(req.RequestLine.RequestTarget, "/httpbin")
	res, err := http.Get(proxyUrl)
	if err != nil {
		return &server.HandlerError{StatusCode: response.BadRequest, Headers: w.GetDefaultHeaders(0), Message: "Proxy err while requesting", Body: []byte {}}
	}
	defer res.Body.Close()
	var capturedBody bytes.Buffer
	teeBody := io.TeeReader(res.Body, &capturedBody)
	w.WriteStatusLine(response.OK)
	headers := w.GetDefaultHeaders(0)
	headers.Delete("Content-Length")
	headers.Set("Transfer-Encoding", "chunked")
	headers.Set("Trailer", "X-Content-SHA256, X-Content-Length")
	w.WriteHeaders(headers)
	buf := make([]byte, 1024)
	for {
		n, err := teeBody.Read(buf)
		if n > 0 {
			_, err = w.WriteChunkedBody(buf[:n])
			if err != nil {
				fmt.Println("Error writing chunked body:", err)
				break
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Println("Error reading response body:", err)
			break
		}
	}
	headers.Set("X-Content-Length", strconv.Itoa(len(capturedBody.Bytes())))
	sum := sha256.Sum256(capturedBody.Bytes())
	sha256Body := hex.EncodeToString(sum[:])
	headers.Set("X-Content-SHA256", sha256Body)
	_, err = w.WriteChunkedBodyDone(headers)
	if err != nil {
		fmt.Println("Error writing chunked body done:", err)
	}
	return nil
}

func Handler(w *response.Writer, req *request.Request) *server.HandlerError {
	if strings.HasPrefix(req.RequestLine.RequestTarget, "/httpbin") {
		proxyHandler(w, req)
		return nil
	}

	if strings.HasPrefix(req.RequestLine.RequestTarget, "/video") {
		videoData, err := os.ReadFile("assets/vim.mp4")
		if err != nil {
			return &server.HandlerError{
				StatusCode: response.InternalServerError,
				Message:    "Could not find the video file",
				Headers:    w.GetDefaultHeaders(0),
				Body:       []byte{},
			}
		}
		w.WriteStatusLine(response.OK)
		headers := w.GetDefaultHeaders(len(videoData))
    	headers.Set("Content-Type", "video/mp4")
		w.WriteHeaders(headers)
    	w.WriteBody(videoData)
		return nil
    }

	if req.RequestLine.RequestTarget == "/yourproblem" {
		resBody :=[]byte(`<html>
						<head>
							<title>400 Bad Request</title>
						</head>
						<body>
							<h1>Internal Server Error</h1>
							<p>Your request honestly kinda sucked.</p>
						</body></html>`)
		headers := w.GetDefaultHeaders(len(resBody))
		headers.Set("Content-Type", "text/html")
		return &server.HandlerError{
			StatusCode: response.BadRequest, 
			Message: "Your request honestly kinda sucked.", 
			Headers: headers,
			Body: resBody}
	}
	if req.RequestLine.RequestTarget == "/myproblem" {
		resBody := []byte(`<html>
						<head>
							<title>500 Internal Server Error</title>
						</head>
						<body>
							<h1>Internal Server Error</h1>
							<p>Okay, you know what? This one is on me.</p>
						</body></html>`)
		headers := w.GetDefaultHeaders(len(resBody))
		headers.Set("Content-Type", "text/html")
		return &server.HandlerError{
			StatusCode: response.InternalServerError, 
			Message: "Okay, you know what? This one is on me\n", 
			Headers: headers,
			Body: resBody}
	}

	succResBody := "<html>" +
				"<head>"+
				" <title>200 OK</title>"+
				"</head>"+
				"<body>"+
					"<h1>Success!</h1>"+
					"<p>Your request was an absolute banger.</p>"+
				"</body>"+
				"</html>"
	w.WriteStatusLine(response.OK)
	headers := w.GetDefaultHeaders(len(succResBody))
	headers.Set("Content-Type", "text/html")
	w.WriteHeaders(headers)
	w.WriteBody([]byte(succResBody))
	return nil
}

func main() {
	server, err := server.Serve(Handler, port)
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}