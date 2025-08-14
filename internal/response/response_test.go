package response

import (
	"bytes"
	"testing"

	"github.com/WOsaka/httpfromtcp/internal/headers"
	"github.com/stretchr/testify/assert"
)

func TestWriteStatusLine(t *testing.T) {
	// Test: StatusOK
	var buf bytes.Buffer
	writer := &Writer{Writer: &buf}
	err := writer.WriteStatusLine(StatusOK)
	assert.NoError(t, err)
	assert.Equal(t, "HTTP/1.1 200 OK\n", buf.String())

	// Test: StatusBadRequest
	buf.Reset()
	err = writer.WriteStatusLine(StatusBadRequest)
	assert.NoError(t, err)
	assert.Equal(t, "HTTP/1.1 400 Bad Request\n", buf.String())

	// Test: StatusInternalServerError
	buf.Reset()
	err = writer.WriteStatusLine(StatusInternalServerError)
	assert.NoError(t, err)
	assert.Equal(t, "HTTP/1.1 500 Internal Server Error\n", buf.String())

	// Test: Default case
	buf.Reset()
	err = writer.WriteStatusLine(404)
	assert.NoError(t, err)
	assert.Equal(t, "HTTP/1.1 404 \n", buf.String())
}

func TestGetDefaultHeaders(t *testing.T) {
	headers := GetDefaultHeaders(123)
	assert.Equal(t, "123", headers["content-length"])
	assert.Equal(t, "close", headers["connection"])
	assert.Equal(t, "text/plain", headers["content-type"])
}

func TestWriteHeaders(t *testing.T) {
	// Test: Writing headers
	var buf bytes.Buffer
	writer := &Writer{Writer: &buf, writerState: StatusLineWritten}
	headers := headers.NewHeaders()
	headers.Set("Content-Length", "123")
	headers.Set("Connection", "close")
	headers.Set("Content-Type", "text/plain")

	err := writer.WriteHeaders(headers)
	assert.NoError(t, err)
	assert.Contains(t, buf.String(), "Content-Length: 123")
	assert.Contains(t, buf.String(), "Connection: close")
	assert.Contains(t, buf.String(), "Content-Type: text/plain")
}

func TestWriteBody(t *testing.T) {
	// Test: Writing body
	var buf bytes.Buffer
	writer := &Writer{Writer: &buf, writerState: HeadersWritten}
	body := []byte("Hello, World!")

	n, err := writer.WriteBody(body)
	assert.NoError(t, err)
	assert.Equal(t, len(body), n)
	assert.Equal(t, "Hello, World!", buf.String())
}

func TestWriteChunkedBodyAndDone(t *testing.T) {
	var buf bytes.Buffer
	writer := &Writer{Writer: &buf, writerState: HeadersWritten}

	// Test WriteChunkedBody
	data := []byte("chunked data")
	n, err := writer.WriteChunkedBody(data)
	assert.NoError(t, err)
	// Should write: <len in hex>\r\n<data>\r\n
	expected := "C\r\nchunked data\r\n" // len("chunked data") == 12 == 0xC
	assert.Equal(t, len(expected), n)
	assert.Equal(t, expected, buf.String())

	// Test WriteChunkedBodyDone
	n2, err := writer.WriteChunkedBodyDone()
	assert.NoError(t, err)
	assert.Equal(t, 5, n2) // "0\r\n\r\n" is 5 bytes
	assert.Equal(t, expected+"0\r\n\r\n", buf.String())

	// State should be BodyWritten after done
	assert.Equal(t, BodyWritten, writer.writerState)

	// Test error if state is not HeadersWritten
	writer2 := &Writer{Writer: &buf, writerState: BodyWritten}
	_, err = writer2.WriteChunkedBody(data)
	assert.Error(t, err)
	_, err = writer2.WriteChunkedBodyDone()
	assert.Error(t, err)
}
