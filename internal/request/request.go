package request

import (
	"errors"
	"io"
	"log"
	"strings"
)

type Request struct {
	RequestLine RequestLine
}

type RequestLine struct {
	Method        string
	RequestTarget string
	HttpVersion   string
}

func parseRequestLine(req string) (*Request, error) {
	var requestLineResult RequestLine

	n := strings.Index(req, "\r\n")
	if n == -1 {
		return nil, errors.New("The Request is not correct")
	}

	requestLine := strings.SplitN(req[:n], " ", 3)

	if len(requestLine) != 3 {
		return nil, errors.New("Not enough parts for Request line header")
	}

	method := requestLine[0]
	if method != strings.ToUpper(method) {
		return nil, errors.New("Method is not all capitalised")
	}
	requestLineResult.Method = method

	requestLineResult.RequestTarget = requestLine[1]

	_, httpVersion, isCorrect := strings.Cut(requestLine[2], "/")
	if isCorrect == false {
		return nil, errors.New("not a valid HTTP version defined")
	}
	if httpVersion != "1.1" {
		return nil, errors.New("HTTP version is NOT 1.1")
	}

	requestLineResult.HttpVersion = httpVersion

	return &Request{
		RequestLine: requestLineResult,
	}, nil
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	n, err := io.ReadAll(reader)
	if err != nil {
		log.Fatal("error ", err)
	}

	request := string(n)

	res, err := parseRequestLine(request)
	if err != nil {
		return nil, err
	}

	return res, err
}
