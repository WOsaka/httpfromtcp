package server

import (
	"bytes"
	"testing"

	"github.com/WOsaka/httpfromtcp/internal/response"
	"github.com/stretchr/testify/assert"
)

func TestWriteError(t *testing.T) {
	// Test: Writing an error to response.Writer
	var buf bytes.Buffer
	writer := &response.Writer{Writer: &buf}
	err := writeError(writer, HandlerError{
		Message:    "Something went wrong\n",
		StatusCode: response.StatusInternalServerError,
	})
	assert.NoError(t, err)
	assert.Contains(t, buf.String(), "HTTP/1.1 500 Internal Server Error")
	assert.Contains(t, buf.String(), "Content-Length: 21")
	assert.Contains(t, buf.String(), "Connection: close")
	assert.Contains(t, buf.String(), "Content-Type: text/plain")
}
