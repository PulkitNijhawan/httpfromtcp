package request

import (
	"errors"
	"github.com/PulkitNijhawan/httpfromtcp/internal/headers"
	"github.com/PulkitNijhawan/httpfromtcp/internal/util"
	"io"
	"strconv"
	"strings"
)

const bufferSize = 8

type Request struct {
	RequestLine RequestLine
	Headers     headers.Headers
	Body        []byte
	state       int
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

func (rl *RequestLine) parseRequestLine(data []byte) (int, error) {
	idx := util.FindLineEnd(data)
	if idx == -1 {
		return 0, nil
	}
	startLine := string(data[:idx])
	parts := strings.Fields(startLine)

	if len(parts) != 3 {
		return 0, errors.New("invalid request line format")
	}

	if !util.IsAllUpper(parts[0]) {
		return 0, errors.New("invalid method")
	}

	if !strings.Contains(parts[2], "1.1") {
		return 0, errors.New("invalid http version")
	}

	rl.Method = parts[0]
	rl.RequestTarget = parts[1]
	rl.HttpVersion = strings.TrimPrefix(parts[2], "HTTP/")
	return idx + 2, nil
}

func (r *Request) parseBody(data []byte) (int, bool, error) {
	contentLength, ok := r.Headers.Get("Content-Length")
	if !ok {
		return 0, true, nil
	}

	r.Body = append(r.Body, data...)

	contentLengthInt, err := strconv.Atoi(contentLength)
	if err != nil || len(r.Body) > contentLengthInt {
		return 0, false, errors.New("bad content-length")
	}
	if len(r.Body) == contentLengthInt {
		return len(data), true, nil
	}
	return len(data), false, nil
}

func (r *Request) parseSingle(data []byte) (int, error) {
	switch r.state {
	case 0:
		consumed, err := r.RequestLine.parseRequestLine(data)
		if err != nil {
			return 0, err
		}
		if consumed == 0 {
			return 0, nil
		}
		r.state = 1
		return consumed, err
	case 1:
		consumed, done, err := r.Headers.Parse(data)
		if err != nil {
			return 0, err
		}
		if done {
			r.state = 2
		}
		return consumed, nil
	case 2:
		consumed, done, err := r.parseBody(data)
		if err != nil {
			return 0, err
		}
		if done {
			r.state = 3
		}
		return consumed, nil
	default:
		return 0, errors.New("error: trying to read data in a done state")
	}
}

type BufferedReader struct {
	buf      []byte
	writePos int
}

func newBufferedReader(initialSize int) *BufferedReader {
	return &BufferedReader{
		buf:      make([]byte, initialSize),
		writePos: 0,
	}
}

func (br *BufferedReader) growIfNeeded() {
	if br.writePos == len(br.buf) {
		newBuf := make([]byte, 2*len(br.buf))
		copy(newBuf, br.buf)
		br.buf = newBuf
	}
}

func (br *BufferedReader) readFrom(reader io.Reader) (int, error) {
	br.growIfNeeded()
	n, err := reader.Read(br.buf[br.writePos:])
	if n > 0 {
		br.writePos += n
	}
	return n, err
}

func (br *BufferedReader) consume(n int) {
	if n > 0 {
		copy(br.buf, br.buf[n:br.writePos])
		br.writePos -= n
	}
}

func (br *BufferedReader) data() []byte {
	return br.buf[:br.writePos]
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	br := newBufferedReader(bufferSize)
	request := Request{
		RequestLine: RequestLine{},
		Headers:     make(headers.Headers),
		state:       0,
	}

	for request.state != 3 {
		n, err := br.readFrom(reader)
		if n > 0 {
			for {
				consumed, pErr := request.parseSingle(br.data())
				if pErr != nil {
					return nil, pErr
				}
				if consumed == 0 {
					break
				}
				br.consume(consumed)
				if request.state == 3 {
					break
				}
			}
		}
		if err == io.EOF {
			if request.state != 3 {
				return nil, errors.New("incomplete request")
			}
			break
		}
		if err != nil {
			return nil, err
		}
	}
	return &request, nil
}
