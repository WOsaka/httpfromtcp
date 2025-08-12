package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/WOsaka/httpfromtcp/internal/request"
	"github.com/WOsaka/httpfromtcp/internal/server"
)

const port = 42069
func handler (w io.Writer, req *request.Request) *server.HandlerError {
	if req.RequestLine.RequestTarget == "/yourproblem" {
		return &server.HandlerError{
			Message: "Your problem is not my problem\n",
			StatusCode: 400,
		}
	}
	if req.RequestLine.RequestTarget == "/myproblem" {
		return &server.HandlerError{
			Message: "Woopsie, my bad\n",
			StatusCode: 500,
		}
	}
	response := "All good, frfr\n" 
	if _, err := w.Write([]byte(response)); err != nil {
		return &server.HandlerError{
			Message: fmt.Sprintf("Failed to write response: %s", err),
			StatusCode: 500,
		}
	}
	return nil
}

func main() {
	server, err := server.Serve(port, handler)
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}
