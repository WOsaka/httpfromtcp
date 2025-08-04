package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

func main() {
	file, err := os.Open("messages.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	data := make([]byte, 8)
	line := ""
	for {
		n, err := file.Read(data)
		if err != nil {
			if err == io.EOF {
				break
			}
			log.Fatal(err)
		}
		parts := strings.Split(string(data[:n]), "\n")
		line += parts[0]
		if len(parts) > 1 {
			fmt.Printf("read: %s\n", line)
			line = ""
			line += parts[1]
		}
	}
	fmt.Printf("read: %s\n", line)
}
