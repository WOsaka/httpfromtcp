package response

import (
	"fmt"
	"io"
	"strings"

	"github.com/WOsaka/httpfromtcp/internal/headers"
)

type StatusCode int

const (
	StatusOK                  StatusCode = 200
	StatusBadRequest          StatusCode = 400
	StatusInternalServerError StatusCode = 500
)

type WriterState int

const (
	StatusLineWritten WriterState = iota
	HeadersWritten
	BodyWritten
)

type Writer struct {
	io.Writer
	writerState WriterState
}

func (w *Writer) WriteChunkedBody(p []byte) (int, error) {
	if w.writerState != HeadersWritten {
		return 0, fmt.Errorf("writer is in invalid state: %v", w.writerState)
	}
	chunk := fmt.Sprintf("%X\r\n%s\r\n", len(p), p)
	n, err := w.Write([]byte(chunk))
	if err != nil {
		return 0, err
	}
	return n, nil
}

func (w *Writer) WriteChunkedBodyDone() (int, error) {
	if w.writerState != HeadersWritten {
		return 0, fmt.Errorf("writer is in invalid state: %v", w.writerState)
	}
	chunk := "0\r\n\r\n"
	n, err := w.Write([]byte(chunk))
	if err != nil {
		return 0, err
	}
	w.writerState = BodyWritten
	return n, nil
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	switch statusCode {
	case StatusOK:
		_, err := w.Write([]byte(fmt.Sprintf("HTTP/1.1 %d OK\n", StatusOK)))
		if err != nil {
			return fmt.Errorf("error writing StatusOk: %w", err)
		}
	case StatusBadRequest:
		_, err := w.Write([]byte(fmt.Sprintf("HTTP/1.1 %d Bad Request\n", StatusBadRequest)))
		if err != nil {
			return fmt.Errorf("error writing StatusBadRequest: %w", err)
		}
	case StatusInternalServerError:
		_, err := w.Write([]byte(fmt.Sprintf("HTTP/1.1 %d Internal Server Error\n", StatusInternalServerError)))
		if err != nil {
			return fmt.Errorf("error writing StatusInternalServerError: %w", err)
		}
	default:
		_, err := w.Write([]byte(fmt.Sprintf("HTTP/1.1 %d \n", statusCode)))
		if err != nil {
			return fmt.Errorf("error writing default: %w", err)
		}
	}
	w.writerState = StatusLineWritten
	return nil
}

func GetDefaultHeaders(contentLen int) headers.Headers {
	headers := headers.NewHeaders()
	headers.Set("Content-Length", fmt.Sprint(contentLen))
	headers.Set("Connection", "close")
	headers.Set("Content-Type", "text/plain")
	return headers
}

func (w *Writer) WriteHeaders(headers headers.Headers) error {
	if w.writerState != StatusLineWritten {
		return fmt.Errorf("writer is in invalid state: %v", w.writerState)
	}
	for key, value := range headers {
		parts := strings.Split(key, "-")
		for i, part := range parts {
			if len(part) > 0 {
				parts[i] = strings.ToUpper(part[:1]) + strings.ToLower(part[1:])
			}
		}
		key = strings.Join(parts, "-")
		_, err := fmt.Fprintf(w, "%s: %s\r\n", key, value)
		if err != nil {
			return fmt.Errorf("err writing headers: %w", err)
		}
	}
	_, err := w.Write([]byte("\r\n")) 
	if err != nil {
		return fmt.Errorf("err writing headers: %w", err)
	}
	w.writerState = HeadersWritten
	return nil
}

func (w *Writer) WriteBody(p []byte) (int, error) {
	if w.writerState != HeadersWritten {
		return 0, fmt.Errorf("writer is in invalid state: %v", w.writerState)
	}
	n, err := w.Write(p)
	if err != nil {
		return 0, err
	}
	w.writerState = BodyWritten
	return n, nil
}
