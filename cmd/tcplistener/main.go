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

		fmt.Println("Request line:")
		fmt.Printf("- Method: %s\n", res.RequestLine.Method)
		fmt.Printf("- Target: %s\n", res.RequestLine.RequestTarget)
		fmt.Printf("- Version: %s\n", res.RequestLine.HttpVersion)
		fmt.Println()
		fmt.Println("Headers:")
		for key, val := range res.Headers {
			fmt.Printf("- %s: %s\n", key, val)
		}
		fmt.Println("Body:")
		fmt.Println(string(res.Body))

		fmt.Println("\nConnection will be closed..")
	}
}
