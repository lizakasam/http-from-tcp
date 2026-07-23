package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
)

func getLinesChannel(f io.ReadCloser) <-chan string {
	out := make(chan string, 1)
	var line string

	go func() {
		for {
			data := make([]byte, 8)
			n, err := f.Read(data)
			if err != nil {
				break
			}

			data = data[:n]
			if i := bytes.IndexByte(data, '\n'); i != -1 {
				line += string(data[:i])
				data = data[i+1:]

				out <- line
				line = ""
			}

			line += string(data)
		}

		if len(line) != 0 {
			out <- line
		}

		defer f.Close()
		defer close(out)
	}()

	return out
}

func main() {
	f, err := os.Open("messages.txt")

	if err != nil {
		log.Fatal("error", err)
	}

	for line := range getLinesChannel(f) {
		fmt.Printf("read: %s\n", line)
	}
}
