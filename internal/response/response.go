package response

import (
	"fmt"
	"io"

	"github.com/WOsaka/httpfromtcp/internal/headers"
)

type StatusCode int

const (
	StatusOK                  StatusCode = 200
	StatusBadRequest          StatusCode = 300
	StatusInternalServerError StatusCode = 400
)

func WriteStatusLine(w io.Writer, statusCode StatusCode) error {
	switch statusCode {
	case StatusOK:
		_, err := w.Write([]byte("HTTP/1.1 200 OK\n"))
		if err != nil {
			return fmt.Errorf("error writing StatusOk: %w", err)
		}
	case StatusBadRequest:
		_, err := w.Write([]byte("HTTP/1.1 300 Bad Request\n"))
		if err != nil {
			return fmt.Errorf("error writing StatusBadRequest: %w", err)
		}
	case StatusInternalServerError:
		_, err := w.Write([]byte("HTTP/1.1 500 Internal Server Error\n"))
		if err != nil {
			return fmt.Errorf("error writing StatusInternalServerError: %w", err)
		}
	default:
		_, err := w.Write([]byte(fmt.Sprintf("HTTP/1.1 %d \n", statusCode)))
		if err != nil {
			return fmt.Errorf("error writing default: %w", err)
		}
	}
	return nil
}

func GetDefaultHeaders(contentLen int) headers.Headers {
	headers := headers.NewHeaders()
	headers.Set("Content-Length", fmt.Sprint(contentLen))
	headers.Set("Connection", "close")
	headers.Set("Content-Type", "text/plain")
	return headers
}

func WriteHeaders(w io.Writer, headers headers.Headers) error {
	cl, _ := headers.Get("Content-Length")
	c, _ := headers.Get("Connection")
	ct, _ := headers.Get("Content-Type")
	_, err := fmt.Fprintf(w, "Content-Length: %s\r\nConnection: %s\r\nContent-Type: %s\r\n\r\n", cl, c, ct)
	if err != nil {
		return fmt.Errorf("err writing headers: %w", err)
	}
	return nil
}
