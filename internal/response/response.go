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

type Writer struct {
	output  io.Writer
	Headers headers.Headers
}

func NewWriter(w io.Writer) *Writer {
	return &Writer{
		output:  w,
		Headers: headers.NewHeaders(),
	}
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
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
		w.output, "HTTP/1.1 %d %s\r\n",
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

func (w *Writer) WriteHeaders(headers headers.Headers) error {
	for name, val := range headers {
		if _, err := fmt.Fprintf(w.output, "%s: %s\r\n", name, val); err != nil {
			return err
		}
	}
	_, err := io.WriteString(w.output, "\r\n")
	return err
}

func (w *Writer) WriteBody(p []byte) (int, error) {
	return w.output.Write(p)
}
