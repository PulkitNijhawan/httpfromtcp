package server

import (
	"errors"
	"fmt"
	"github.com/PulkitNijhawan/httpfromtcp/internal/headers"
	"github.com/PulkitNijhawan/httpfromtcp/internal/request"
	"github.com/PulkitNijhawan/httpfromtcp/internal/response"
	"net"
	"sync/atomic"
)

type HandlerError struct {
	StatusCode response.StatusCode
	Message    string
	Headers    headers.Headers
	Body       []byte
}

type Handler func(w *response.Writer, req *request.Request) *HandlerError

type Server struct {
	ln      net.Listener
	handler Handler
	state   atomic.Bool
}

func Serve(handler Handler, port int) (*Server, error) {
	address := fmt.Sprintf(":%d", port)
	ln, err := net.Listen("tcp", address)
	if err != nil {
		return nil, fmt.Errorf("tcp start error: %w", err)
	}

	s := &Server{
		ln:      ln,
		handler: handler,
	}
	s.state.Store(true)

	go s.listen()

	return s, nil
}

func (s *Server) Close() error {
	if !s.state.Swap(false) {
		return errors.New("server already closed")
	}
	return s.ln.Close()
}

func (s *Server) listen() {
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			if !s.state.Load() {
				return
			}
			fmt.Printf("Acceptance err: %v\n", err)
			continue
		}
		go s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()
	res := &response.Writer{
		Conn:        conn,
		WriterState: 0,
	}
	req, err := request.RequestFromReader(conn)

	if err != nil {
		s.writeError(res, &HandlerError{StatusCode: response.BadRequest, Headers: res.GetDefaultHeaders(0), Message: "Malformed Request", Body: []byte{}})
		return
	}

	hErr := s.handler(res, req)
	if hErr != nil {
		s.writeError(res, hErr)
		return
	}
}

func (s *Server) writeError(w *response.Writer, hErr *HandlerError) {
	w.WriteStatusLine(hErr.StatusCode)
	w.WriteHeaders(hErr.Headers)
	w.WriteBody(hErr.Body)
}
