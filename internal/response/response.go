package response

import (
	"fmt"
	"io"
	"strconv"

	"github.com/lizakasam/http-from-tcp/internal/headers"
)

type StatusCode int

const (
	StatusOK                  StatusCode = 200
	StatusBadRequest          StatusCode = 400
	StatusInternalServerError StatusCode = 500
)

func WriteStatusLine(w io.Writer, statusCode StatusCode) error {
	reasonPhrase := ""

	switch statusCode {
	case StatusOK:
		reasonPhrase = "OK"

	case StatusBadRequest:
		reasonPhrase = "Bad Request"

	case StatusInternalServerError:
		reasonPhrase = "Internal Server Error"
	}

	_, err := fmt.Fprintf(
		w, "HTTP/1.1 %d %s\r\n",
		statusCode,
		reasonPhrase,
	)

	return err
}

func GetDefaultHeaders(contentLen int) headers.Headers {
	h := headers.NewHeaders()

	h["Content-Length"] = strconv.Itoa(contentLen)
	h["Connection"] = "close"
	h["Content-Type"] = "text/plain"

	return h
}

func WriteHeaders(w io.Writer, headers headers.Headers) error {
	for name, val := range headers {
		if _, err := fmt.Fprintf(w, "%s: %s\r\n", name, val); err != nil {
			return err
		}
	}
	return nil
}
