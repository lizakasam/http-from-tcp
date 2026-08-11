package headers

import (
	"errors"
	"strings"
)

type Headers map[string]string

func NewHeaders() Headers {
	return make(Headers)
}

const tokenChars = "!#$%&'*+-.^_`|~"

func validKey(key string) bool {
	for _, c := range key {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
			continue
		}
		if !strings.ContainsRune(tokenChars, c) {
			return false
		}
	}
	return true
}

func (h Headers) Get(key string) string {
	return h[strings.ToLower(key)]
}

func parseHeadersLine(data string) (key string, value string, err error) {
	if data[0] == ' ' || data[0] == '\t' {
		return "", "", errors.New("error: whitespace before key is not allowed")
	}

	m := strings.Index(data, ":")
	if m == -1 {
		return "", "", errors.New("error: no colon in the header")
	}
	if m == 0 {
		return "", "", errors.New("error: header key is empty")
	}

	if data[m-1] == ' ' || data[m-1] == '\t' {
		return "", "", errors.New("error: whitespace between key and colon")
	}

	key = strings.ToLower(data[:m])

	if !validKey(key) {
		return "", "", errors.New("error: invalid character in header key")
	}

	return key, strings.TrimSpace(data[m+1:]), nil
}

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	dataString := string(data)
	i := strings.Index(dataString, "\r\n")

	// incomplete data so no parsing yet
	if i == -1 {
		return 0, false, nil
	}

	// CRLF at the start of the data → empty line → end of headers
	if i == 0 {
		return 2, true, nil
	}

	// we try to parse the correct data
	k, v, err := parseHeadersLine(string(dataString[:i]))
	if err != nil {
		return 0, false, err
	}

	val, isExisting := h[k]

	if !isExisting {
		h[k] = v
		return i + 2, false, nil
	} else {
		h[k] = val + ", " + v
		return i + 2, false, nil
	}
}
