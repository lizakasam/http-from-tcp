package request

import (
	"errors"
	"io"
	"strconv"
	"strings"

	"github.com/lizakasam/http-from-tcp/internal/headers"
)

type requestState int

const (
	stateInitialized requestState = iota
	requestParsingDone
	headerParsingDone
	stateDone
)

type Request struct {
	RequestLine RequestLine
	ParserState requestState
	Headers     headers.Headers
	Body        []byte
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

		res, bytesConsumed, err := parseRequestLine(request)

		// incorrect
		if bytesConsumed == -1 {
			return 0, err
		}

		// corerct parsing
		if bytesConsumed != 0 {
			totalBytesParsed += bytesConsumed
			r.RequestLine = res.RequestLine
			r.ParserState = requestParsingDone
			return totalBytesParsed, nil
		}

		// incomplete parsing
		if bytesConsumed == 0 {
			return 0, nil
		}
	}

	if r.ParserState == requestParsingDone {
		n, isDone, err := r.Headers.Parse(data)

		if err != nil {
			return 0, err
		}

		// corerct parsing
		if isDone {
			totalBytesParsed += n
			if r.Headers.Get("content-length") == "" || r.Headers.Get("content-length") == "0" {
				r.ParserState = stateDone
			} else {
				r.ParserState = headerParsingDone
			}
			return totalBytesParsed, nil
		}

		if n != 0 {
			return n, nil
		}

		// incomplete parsing
		if n == 0 {
			return 0, nil
		}
	}

	if r.ParserState == headerParsingDone {
		contentLengthString := r.Headers.Get("content-length")
		if contentLengthString == "" {
			r.ParserState = stateDone
			return 0, nil
		}

		contentLength, err := strconv.Atoi(contentLengthString)
		if err != nil || contentLength < 0 {
			return 0, errors.New("error: invalid integer for content length")
		}
		if len(data) > contentLength {
			return 0, errors.New("error: len of body is greater than content length specified")
		} else if len(data) == contentLength {
			r.Body = data
			r.ParserState = stateDone
			return contentLength, nil
		}

		return 0, nil
	}

	return 0, errors.New("error: invalid state")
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
	req := &Request{ParserState: stateInitialized, Headers: headers.NewHeaders()}

	buf := make([]byte, 8)
	readToIndex := 0

	for req.ParserState != stateDone {
		if readToIndex == len(buf) {
			newBuf := make([]byte, len(buf)*2)
			copy(newBuf, buf)
			buf = newBuf
		}

		n, err := reader.Read(buf[readToIndex:])
		if err == io.EOF {
			if req.ParserState == headerParsingDone {
				contentLengthString := req.Headers.Get("content-length")
				if contentLengthString != "" {
					contentLength, convErr := strconv.Atoi(contentLengthString)
					if convErr != nil {
						return nil, errors.New("error: invalid integer for content length")
					}
					if readToIndex < contentLength {
						return nil, errors.New("error: content length defined is more than the body")
					}
				}
			}
			req.ParserState = stateDone
			break
		}
		if err != nil {
			return nil, err
		}

		readToIndex += n

		for readToIndex > 0 && req.ParserState != stateDone {
			bytesConsumed, err := req.parse(buf[:readToIndex])
			if err != nil {
				return nil, err
			}
			copy(buf, buf[bytesConsumed:readToIndex])
			readToIndex -= bytesConsumed
			if bytesConsumed == 0 {
				break
			}
		}
	}

	return req, nil
}
