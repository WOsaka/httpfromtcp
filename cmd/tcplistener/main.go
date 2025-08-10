package main

import (
	"fmt"
	"log"
	"net"

	"github.com/WOsaka/httpfromtcp/internal/request"
)

func main() {

	ln, err := net.Listen("tcp", ":42069")
	if err != nil {
		log.Fatal(err)
	}
	defer ln.Close()

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Fatal(err)
		}

		fmt.Println("Connection accepted")

		req, err := request.RequestFromReader(conn)
		if err != nil {
			log.Fatal(err)
		}

		requestLine := req.RequestLine
		fmt.Printf("Request line:\n- Method: %s\n- Target: %s\n- Version: %s\n", requestLine.Method, requestLine.RequestTarget, requestLine.HttpVersion)

		fmt.Println("Headers:")
		for key, value := range req.Headers {
			fmt.Printf("- %s: %s\n", key, value)
		}

		fmt.Println("Body:")
		fmt.Println(string(req.Body))

		fmt.Println("Connection closed")
	}

}
