package request

import (
	"errors"
	"io"
	"strings"
)

type Request struct {
	RequestLine RequestLine
	ParserState int
}

type RequestLine struct {
	Method        string
	RequestTarget string
	HttpVersion   string
}

func (r *Request) parse(data []byte) (int, error) {
	if r.ParserState == 0 {
		request := string(data)

		for {
			res, bytesConsumed, err := parseRequestLine(request)

			// incorrect
			if bytesConsumed == -1 {
				return 0, err
			}

			// corerct parsing
			if bytesConsumed != 0 {
				r.RequestLine = res.RequestLine
				r.ParserState = 1
				return bytesConsumed, nil
			}

			// incomplete parsing
			if bytesConsumed == 0 {
				return 0, nil
			}
		}
	} else if r.ParserState == 1 {
		return 0, errors.New("error: trying to read data in a done state")
	} else {
		return 0, errors.New("error: not a valid state of parser")
	}
}

func parseRequestLine(req string) (*Request, int, error) {
	var requestLineResult RequestLine

	n := strings.Index(req, "\r\n")
	if n == -1 {
		return nil, 0, nil
	}

	requestLine := strings.SplitN(req[:n], " ", 3)

	if len(requestLine) != 3 {
		return nil, -1, errors.New("Not enough parts for Request line header")
	}

	method := requestLine[0]
	if method != strings.ToUpper(method) {
		return nil, -1, errors.New("Method is not all capitalised")
	}
	if method != "GET" && method != "POST" && method != "DELETE" && method != "PUT" && method != "PATCH" && method != "HEAD" {
		return nil, -1, errors.New("Invalid method type")
	}
	requestLineResult.Method = method

	requestLineResult.RequestTarget = requestLine[1]

	_, httpVersion, isCorrect := strings.Cut(requestLine[2], "/")
	if isCorrect == false {
		return nil, -1, errors.New("not a valid HTTP version defined")
	}
	if httpVersion != "1.1" {
		return nil, -1, errors.New("HTTP version is NOT 1.1")
	}

	requestLineResult.HttpVersion = httpVersion

	return &Request{
		RequestLine: requestLineResult,
	}, n + 2, nil
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	req := &Request{ParserState: 0}
	req.ParserState = 0

	buf := make([]byte, 8)
	readToIndex := 0

	for req.ParserState != 1 {
		if len(buf) == cap(buf) {
			newBuf := make([]byte, len(buf)*2)
			copy(newBuf, buf)
			buf = newBuf
		}

		n, err := reader.Read(buf[readToIndex:])
		if err == io.EOF {
			req.ParserState = 1
			break
		}
		if err != nil {
			return nil, err
		}

		readToIndex += n

		bytesConsumed, err := req.parse(buf[:readToIndex])
		if err != nil {
			return nil, err
		}
		copy(buf, buf[bytesConsumed:readToIndex])
		readToIndex -= bytesConsumed
	}

	return req, nil
}
