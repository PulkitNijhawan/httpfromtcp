package response

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/PulkitNijhawan/httpfromtcp/internal/headers"
)

type Writer struct {
	Conn        net.Conn
	WriterState int
}

type StatusCode int

const (
	OK                  StatusCode = 200
	BadRequest          StatusCode = 400
	InternalServerError StatusCode = 500
)

func (w *Writer) Write(p []byte) (n int, err error) {
	n, err = w.Conn.Write(p)
	return n, err
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	if w.WriterState != 0 {
		return errors.New("out of order response write")
	}
	reasonPhrase := ""
	switch statusCode {
	case OK:
		reasonPhrase = "OK"
	case BadRequest:
		reasonPhrase = "Bad Request"
	case InternalServerError:
		reasonPhrase = "Internal Server Error"
	default:
		reasonPhrase = ""
	}
	_, err := fmt.Fprintf(w, "HTTP/1.1 %v %s\r\n", statusCode, reasonPhrase)
	if err != nil {
		return err
	}
	w.WriterState = 1
	return nil
}

func (w *Writer) GetDefaultHeaders(contentLen int) headers.Headers {
	headers := make(headers.Headers)
	headers.Set("Content-Length", strconv.Itoa(contentLen))
	headers.Set("Connection", "close")
	headers.Set("Content-Type", "text/plain")
	return headers
}

func (w *Writer) WriteHeaders(headers headers.Headers) error {
	if w.WriterState != 1 {
		return errors.New("out of order response write")
	}
	for hKey, hValue := range headers {
		hResponse := fmt.Sprintf("%s: %s\r\n", hKey, hValue)
		_, err := w.Write([]byte(hResponse))
		if err != nil {
			return err
		}
	}
	_, err := w.Write([]byte("\r\n"))
	if err == nil {
		w.WriterState = 2
	}
	return err
}

func (w *Writer) WriteBody(p []byte) (n int, err error) {
	if w.WriterState != 2 {
		return 0, errors.New("out of order response write")
	}
	n, err = w.Write(p)
	if err != nil {
		return 0, err
	}
	w.WriterState = 3
	return n, err
}

func (w *Writer) WriteChunkedBody(p []byte) (n int, err error) {
	if w.WriterState != 2 {
		return 0, errors.New("out of order response write")
	}
	chunkSize := len(p)
	nTotal := 0
	n, err = fmt.Fprintf(w, "%x\r\n", chunkSize)
	if err != nil {
		return nTotal, err
	}

	nTotal += n
	n, err = w.Write(p)
	if err != nil {
		return nTotal, err
	}

	n, err = w.Write([]byte("\r\n"))
	if err != nil {
		return nTotal, err
	}
	nTotal += n
	return nTotal, nil
}

func (w *Writer) WriteChunkedBodyDone(h headers.Headers) (int, error) {
	if w.WriterState != 2 {
		return 0, fmt.Errorf("cannot write body in state %d", w.WriterState)
	}
	nTotal := 0
	n, err := w.Write([]byte("0\r\n"))
	nTotal += n
	_, ok := h.Get("Trailer")
	if ok {
		n, err := w.WriteTrailers(h)
		if err != nil {
			return nTotal, err
		}
		nTotal += n
	}
	n, err = w.Write([]byte("\r\n"))
	if err != nil {
		return n, err
	}
	nTotal += n
	w.WriterState = 3
	return nTotal, nil
}

func (w *Writer) WriteTrailers(h headers.Headers) (int, error) {
	if w.WriterState != 2 {
		return 0, fmt.Errorf("cannot write trailer in state %d", w.WriterState)
	}
	trailerHeaders, _ := h.Get("Trailer")
	trailerHeadersSlice := strings.Split(trailerHeaders, ", ")[:]
	nTotal := 0
	for _, trailerHeader := range trailerHeadersSlice {
		trailerHeaderValue, _ := h.Get(trailerHeader)
		hResponse := fmt.Sprintf("%s: %s\r\n", trailerHeader, trailerHeaderValue)
		n, err := w.Write([]byte(hResponse))
		if err != nil {
			return 0, err
		}
		nTotal += n
	}
	return nTotal, nil
}
