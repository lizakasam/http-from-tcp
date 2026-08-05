package main

import (
	"fmt"
	"log"
	"net"

	"github.com/lizakasam/http-from-tcp/internal/request"
)

func main() {
	listener, err := net.Listen("tcp", ":42069")

	if err != nil {
		log.Fatal("error", err)
	}

	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal("error", err)
		}
		fmt.Println("Connection to TCP has been established..")

		res, err := request.RequestFromReader(conn)
		if err != nil {
			log.Fatal("error", err)
		}
		fmt.Printf(`Request line:
		- Method: %s
		- Target: %s
		- Version: %s`, res.RequestLine.Method, res.RequestLine.RequestTarget, res.RequestLine.HttpVersion)

		fmt.Println("\nConnection will be closed..")
	}
}
