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
}

type HandlerError struct {
	statusCode response.StatusCode
	errMsg     string
}

type Handler func(w io.Writer, req *request.Request) *HandlerError {

}

func (s *Server) Close() error {
	s.closed.Store(true)

	return s.listener.Close()
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()
	body := []byte("Hello World!\n")

	if err := response.WriteStatusLine(conn, response.StatusOK); err != nil {
		return
	}
	if err := response.WriteHeaders(conn, response.GetDefaultHeaders(len(body))); err != nil {
		return
	}
	if _, err := conn.Write([]byte("\r\n")); err != nil {
		return
	}
	_, _ = conn.Write(body)
}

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

func Serve(port int, h Handler) (*Server, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, err
	}

	server := &Server{
		listener: listener,
	}

	go server.listen()

	return server, nil
}
