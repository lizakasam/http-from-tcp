package headers

import (
	"errors"
	"strings"
)

type Headers map[string]string

func NewHeaders() Headers {
	return make(Headers)
}

type headersParsing struct {
	headers     Headers
	parserState bool
}

func parseHeadersLine(data string) (key string, value string, err error) {
	if string(data[0]) == " " {
		return "", "", errors.New("error: whitespace before key is not allowed")
	}

	m := strings.Index(data, ":")
	if m == -1 {
		return "", "", errors.New("error: no colon in the header")
	}

	n := data[m-1]
	if (n >= 'a' && n <= 'z') || (n >= 'A' && n <= 'Z') {
		return string(data[:m]), strings.TrimSpace(string(data[m+1:])), nil
	} else {
		return "", "", errors.New("error: between key value and colon we have no valid char")
	}
}

func (h Headers) Parse(data []byte) (n int, done bool, err error) {

	dataString := string(data)
	dataStringLowercase := strings.ToLower(dataString)
	i := strings.Index(dataStringLowercase, "\r\n")

	// incomplete data so no parsing yet
	if i == -1 {
		return 0, false, nil
	}

	// if newline only contains \r\n then its done
	if dataString[i:] == "\r\n" {
		return 0, true, nil
	}

	// we try to parse the correct data
	k, v, err := parseHeadersLine(string(dataString[:i]))
	if err != nil {
		return 0, false, err
	}

	if k != "" && v != "" {
		h[k] = v
	}

	return i + 2, false, nil
}
