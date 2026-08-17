package server

import (
	"fmt"
	"io"
	"net"
	"sync/atomic"

	"github.com/lizakasam/http-from-tcp/internal/request"
	"github.com/lizakasam/http-from-tcp/internal/response"
)

type Server struct {
	listener net.Listener
	closed   atomic.Bool
	handler  Handler
}

type HandlerError struct {
	StatusCode response.StatusCode
	ErrMsg     string
}

type Handler func(w *response.Writer, req *request.Request)

func (s *Server) listen() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			if s.closed.Load() {
				return
			}
			continue
		}

		go s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()

	req, err := request.RequestFromReader(conn)
	if err != nil {
		handleErr := &HandlerError{
			StatusCode: response.StatusBadRequest,
			ErrMsg:     "Bad Request\n",
		}
		_ = handleErr.Write(conn)
		return
	}

	writer := response.NewWriter(conn)
	s.handler(writer, req)
}

func (h *HandlerError) Write(w io.Writer) error {
	writer := response.NewWriter(w)
	body := []byte(h.ErrMsg)

	if err := writer.WriteStatusLine(h.StatusCode); err != nil {
		return err
	}

	headers := response.GetDefaultHeaders(len(body))
	if err := writer.WriteHeaders(headers); err != nil {
		return err
	}
	_, err := writer.WriteBody(body)
	return err
}

func Serve(port int, h Handler) (*Server, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, err
	}

	server := &Server{
		listener: listener,
		handler:  h,
	}

	go server.listen()

	return server, nil
}

func (s *Server) Close() error {
	s.closed.Store(true)
	return s.listener.Close()
}
