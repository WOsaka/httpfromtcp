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
	err := WriteStatusLine(&buf, StatusOK)
	assert.NoError(t, err)
	assert.Equal(t, "HTTP/1.1 200 OK\n", buf.String())

	// Test: StatusBadRequest
	buf.Reset()
	err = WriteStatusLine(&buf, StatusBadRequest)
	assert.NoError(t, err)
	assert.Equal(t, "HTTP/1.1 300 Bad Request\n", buf.String())

	// Test: StatusInternalServerError
	buf.Reset()
	err = WriteStatusLine(&buf, StatusInternalServerError)
	assert.NoError(t, err)
	assert.Equal(t, "HTTP/1.1 500 Internal Server Error\n", buf.String())

	// Test: Default case
	buf.Reset()
	err = WriteStatusLine(&buf, 404)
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
	headers := headers.NewHeaders()
	headers.Set("Content-Length", "123")
	headers.Set("Connection", "close")
	headers.Set("Content-Type", "text/plain")

	err := WriteHeaders(&buf, headers)
	assert.NoError(t, err)
	assert.Contains(t, buf.String(), "Content-Length: 123")
	assert.Contains(t, buf.String(), "Connection: close")
	assert.Contains(t, buf.String(), "Content-Type: text/plain")
}
