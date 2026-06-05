package headers

import (
	"errors"
	"fmt"
	"github.com/PulkitNijhawan/httpfromtcp/internal/util"
	"strings"
)

type Headers map[string]string

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	idx := util.FindLineEnd(data)
	if idx == -1 {
		return 0, false, nil
	}
	if idx == 0 {
		return 2, true, nil
	}

	headerData := string(data[:idx])
	headerSplit := strings.SplitN(headerData, ":", 2)
	if strings.HasSuffix(headerSplit[0], " ") {
		return 0, false, errors.New("invalid header")
	}
	if !util.IsValidHeaderKey(headerSplit[0]) {
		return 0, false, errors.New("invalid char in header")
	}

	headerKey := strings.ToLower(strings.TrimSpace(headerSplit[0]))
	headerValue := strings.TrimSpace(headerSplit[1])
	if v, ok := h[headerKey]; ok {
		h[headerKey] = fmt.Sprintf("%s, %s", v, headerValue)
	} else {
		h[headerKey] = headerValue
	}

	return idx + 2, false, nil
}

func (h Headers) Get(key string) (string, bool) {
	if h == nil {
		return "", false
	}
	val, ok := h[strings.ToLower(key)]
	return val, ok
}

func (h Headers) Set(key, value string) {
	if h == nil {
		return
	}

	h[strings.ToLower(strings.TrimSpace(key))] = strings.TrimSpace(value)
}

func (h Headers) Delete(key string) {
	if h == nil {
		return
	}

	delete(h, strings.ToLower(strings.TrimSpace(key)))
}
