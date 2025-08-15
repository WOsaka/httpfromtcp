package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/WOsaka/httpfromtcp/internal/headers"
	"github.com/WOsaka/httpfromtcp/internal/request"
	"github.com/WOsaka/httpfromtcp/internal/response"
	"github.com/WOsaka/httpfromtcp/internal/server"
)

const port = 42069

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

func handler(w *response.Writer, req *request.Request) {
	target := req.RequestLine.RequestTarget
	if strings.HasPrefix(target, "/httpbin") {
		proxyHandler(w, req)
	} else if target == "/video" {
		videoHandler(w, req)
	} else {
		directResponseHandler(w, req)
	}
}

func videoHandler(w *response.Writer, _ *request.Request) {
	video, err := os.ReadFile("/home/oskar/workdir/github.com/WOsaka/httpfromtcp/assets/vim.mp4")
	if err != nil {
		log.Printf("Error opening file: %v", err)
		return
	}

	w.WriteStatusLine(response.StatusOK)
	header := response.GetDefaultHeaders(len(video))	
	header.Override("Content-Type", "video/mp4")
	w.WriteHeaders(header)
	w.WriteBody(video)
}

func proxyHandler(w *response.Writer, req *request.Request) {
	suffix := strings.TrimPrefix(req.RequestLine.RequestTarget, "/httpbin/")
	url := fmt.Sprintf("https://httpbin.org/%s", suffix)
	resp, err := http.Get(url)
	if err != nil {
		log.Printf("Error fetching from httpbin: %v", err)
		return
	}

	w.WriteStatusLine(response.StatusOK)
	header := headers.NewHeaders()
	header.Set("Content-Type", "text/plain")
	header.Set("Transfer-Encoding", "chunked")
	header.Set("Connection", "close")
	header.Set("Trailer", "X-Content-SHA256, X-Content-Length")
	w.WriteHeaders(header)

	buf := make([]byte, 1024)
	var hBuf []byte
	defer resp.Body.Close()
	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			// Write only the valid bytes
			_, writeErr := w.WriteChunkedBody(buf[:n])
			if writeErr != nil {
				log.Printf("Error writing chunked body: %v", writeErr)
				return
			}
			hBuf = append(hBuf, buf[:n]...)
		}
		if err != nil {
			if err != io.EOF {
				log.Printf("Error reading response body: %v", err)
			}
			break // exit loop on EOF or error
		}
	}
	w.WriteChunkedBodyDone()
	trailers := headers.NewHeaders()
	trailers.Set("X-Content-SHA256", fmt.Sprintf("%x", sha256.Sum256(hBuf)))
	trailers.Set("X-Content-Length", fmt.Sprintf("%d", len(hBuf)))
	w.WriteTrailers(trailers)
}

func directResponseHandler(w *response.Writer, req *request.Request) {
	var statusCode response.StatusCode
	var body []byte
	switch req.RequestLine.RequestTarget {
	case "/":
		statusCode = response.StatusOK
		body = []byte(
			"<html>\n" +
				"\t<head>\n" +
				"\t\t<title>200 OK</title>\n" +
				"\t</head>\n" +
				"\t<body>\n" +
				"\t\t<h1>Success!</h1>\n" +
				"\t\t<p>Your request was an absolute banger.</p>\n" +
				"\t</body>\n" +
				"</html>\n",
		)
	case "/yourproblem":
		statusCode = response.StatusBadRequest
		body = []byte(
			"<html>\n" +
				"\t<head>\n" +
				"\t\t<title>400 Bad Request</title>\n" +
				"\t</head>\n" +
				"\t<body>\n" +
				"\t\t<h1>Bad Request</h1>\n" +
				"\t\t<p>Your request honestly kinda sucked.</p>\n" +
				"\t</body>\n" +
				"</html>\n",
		)
	case "/myproblem":
		statusCode = response.StatusInternalServerError
		body = []byte(
			"<html>\n" +
				"\t<head>\n" +
				"\t\t<title>500 Internal Server Error</title>\n" +
				"\t</head>\n" +
				"\t<body>\n" +
				"\t\t<h1>Internal Server Error</h1>\n" +
				"\t\t<p>Okay, you know what? This one is on me.</p>\n" +
				"\t</body>\n" +
				"</html>\n",
		)
	}
	w.WriteStatusLine(statusCode)
	headers := response.GetDefaultHeaders(len(body))
	headers.Override("Content-Type", "text/html")
	w.WriteHeaders(headers)
	w.WriteBody(body)

}
