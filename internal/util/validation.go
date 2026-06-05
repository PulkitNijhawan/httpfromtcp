package util

import "bytes"

var CRLF = []byte("\r\n")

const ValidHeaderSpecialChars = "!#$%&'*+-.^_`|~"

func FindLineEnd(data []byte) int {
	return bytes.Index(data, CRLF)
}

func IsAllUpper(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < 'A' || s[i] > 'Z' {
			return false
		}
	}
	return true
}

func IsValidHeaderKey(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		isAlphaNum := (c >= 'A' && c <= 'Z') ||
			(c >= 'a' && c <= 'z') ||
			(c >= '0' && c <= '9')
		isSpecial := bytes.IndexByte([]byte(ValidHeaderSpecialChars), c) != -1
		if !isAlphaNum && !isSpecial {
			return false
		}
	}
	return true
}
