package request

import (
	"errors"
	"io"
	"strings"

	"github.com/lizakasam/http-from-tcp/internal/headers"
)

type requestState int

const (
	stateInitialized requestState = iota
	requestStateDone
	stateDone
)

type Request struct {
	RequestLine RequestLine
	ParserState requestState
	Headers     headers.Headers
}

type RequestLine struct {
	Method        string
	RequestTarget string
	HttpVersion   string
}

func (r *Request) parse(data []byte) (int, error) {
	totalBytesParsed := 0
	if r.ParserState == stateInitialized {
		request := string(data)

		for {
			res, bytesConsumed, err := parseRequestLine(request)

			// incorrect
			if bytesConsumed == -1 {
				return 0, err
			}

			// corerct parsing
			if bytesConsumed != 0 {
				totalBytesParsed += bytesConsumed
				r.RequestLine = res.RequestLine
				r.ParserState = requestStateDone
				return totalBytesParsed, nil
			}

			// incomplete parsing
			if bytesConsumed == 0 {
				return 0, nil
			}
		}
	} else if r.ParserState == requestStateDone {
		done := false
		hdrs := headers.NewHeaders()

		for done != true {
			n, isDone, err := hdrs.Parse(data)

			if err != nil {
				return 0, errors.New("error: not a valid headers")
			}

			// corerct parsing
			if n != 0 {
				done = isDone
				totalBytesParsed += n
				r.Headers = hdrs
				break
			}

			// incomplete parsing
			if n == 0 {
				return 0, nil
			}
		}

		r.ParserState = stateDone
		return totalBytesParsed, nil

	} else if r.ParserState == stateDone {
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
	req := &Request{ParserState: stateInitialized}

	buf := make([]byte, 8)
	readToIndex := 0

	for req.ParserState != stateDone {
		if len(buf) == cap(buf) {
			newBuf := make([]byte, len(buf)*2)
			copy(newBuf, buf)
			buf = newBuf
		}

		n, err := reader.Read(buf[readToIndex:])
		if err == io.EOF {
			req.ParserState = stateDone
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
