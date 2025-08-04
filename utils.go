package main

import (
	"io"
	"log"
	"strings"
)

func getLinesChannel(f io.ReadCloser) <-chan string {
	lines := make(chan string)

	go func() {
		defer close(lines)
		defer f.Close()

		data := make([]byte, 8)
		line := ""
		for {
			n, err := f.Read(data)
			if err != nil {
				if err == io.EOF {
					break
				}
				log.Fatal(err)
			}
			parts := strings.Split(string(data[:n]), "\n")
			line += parts[0]
			if len(parts) > 1 {
				lines <- line
				line = ""
				line += parts[1]
			}
		}
		lines <- line
	}()
	return lines
}
