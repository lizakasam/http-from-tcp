package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/lizakasam/http-from-tcp/internal/request"
	"github.com/lizakasam/http-from-tcp/internal/response"
	"github.com/lizakasam/http-from-tcp/internal/server"
)

const port = 42069

func main() {
	handler := func(w *response.Writer, req *request.Request) {
		switch req.RequestLine.RequestTarget {
		case "/yourproblem":
			body := []byte(`<html>
  <head>
    <title>400 Bad Request</title>
  </head>
  <body>
    <h1>Bad Request</h1>
    <p>Your request honestly kinda sucked.</p>
  </body>
</html>`)

			w.Headers = response.GetDefaultHeaders(len(body))
			w.Headers["Content-Type"] = "text/html"
			_ = w.WriteStatusLine(response.StatusBadRequest)
			_ = w.WriteHeaders(w.Headers)
			_, _ = w.WriteBody(body)
			return

		case "/myproblem":
			body := []byte(`<html>
  <head>
    <title>500 Internal Server Error</title>
  </head>
  <body>
    <h1>Internal Server Error</h1>
    <p>Okay, you know what? This one is on me.</p>
  </body>
</html>`)

			w.Headers = response.GetDefaultHeaders(len(body))
			w.Headers["Content-Type"] = "text/html"
			_ = w.WriteStatusLine(response.StatusInternalServerError)
			_ = w.WriteHeaders(w.Headers)
			_, _ = w.WriteBody(body)
			return

		}

		body := []byte(`<html>
  <head>
    <title>200 OK</title>
  </head>
  <body>
    <h1>Success!</h1>
    <p>Your request was an absolute banger.</p>
  </body>
</html>`)

		w.Headers = response.GetDefaultHeaders(len(body))
		w.Headers["Content-Type"] = "text/html"
		_ = w.WriteStatusLine(response.StatusOK)
		_ = w.WriteHeaders(w.Headers)
		_, _ = w.WriteBody(body)
	}

	srv, err := server.Serve(port, handler)
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer srv.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}
