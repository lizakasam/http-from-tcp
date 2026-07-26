package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	raddr, _ := net.ResolveUDPAddr("udp", ":42069")

	conn, _ := net.DialUDP("udp", nil, raddr)
	defer conn.Close()

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("> ")
		text, err := reader.ReadString('\n')
		if err != nil {
			log.Fatal(err)
		}

		byteText := []byte(text)

		_, err = conn.Write(byteText)
		if err != nil {
			log.Fatal(err)
		}
	}
}
