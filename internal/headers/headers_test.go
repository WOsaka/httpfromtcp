package headers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHeadersParse(t *testing.T) {
	// Test: Valid single header
	headers := NewHeaders()
	data := []byte("Host: localhost:42069\r\n\r\n")
	n, done, err := headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "localhost:42069", headers["host"])
	assert.Equal(t, 23, n)
	assert.False(t, done)

	// Test: Valid single header with extra whitespace
	headers = NewHeaders()
	data = []byte("Host:    localhost:42069    \r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "localhost:42069", headers["host"])
	assert.Equal(t, 30, n)
	assert.False(t, done)

	// Test: Valid 2 headers with existing headers
	headers = NewHeaders()
	data = []byte("Host: localhost:42069\r\nUser-Agent: curl/7.81.0\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, 23, n)
	assert.Equal(t, "localhost:42069", headers["host"])
	assert.False(t, done)
	data = []byte("User-Agent: curl/7.81.0\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, 25, n)
	assert.Equal(t, "curl/7.81.0", headers["user-agent"])
	assert.False(t, done)

	// Test: Valid done
	headers = NewHeaders()
	data = []byte("\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	assert.Equal(t, 2, n)
	assert.True(t, done)

	// Test: Invalid spacing header
	headers = NewHeaders()
	data = []byte("Host : localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: Invalid character in the key
	headers = NewHeaders()
	data = []byte("H@st: localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: Header already exists in headers
	headers = NewHeaders()
	headers["set-person"] = "lane-loves-go"
	data = []byte("Set-Person: prime-loves-zig\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "lane-loves-go, prime-loves-zig", headers["set-person"])
	assert.Equal(t, 29, n)
	assert.False(t, done)

	// Test: Invalid field name
	headers = NewHeaders()
	data = []byte("Host localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)
}

func TestDone(t *testing.T) {
	headers := NewHeaders()
	data := []byte("Host localhost:42069\r\n\r\n")
	n, done, err := headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)
}

func TestHeadersSet(t *testing.T) {
	// Test: Setting a new header
	headers := NewHeaders()
	headers.Set("Content-Type", "application/json")
	assert.Equal(t, "application/json", headers["content-type"])

	// Test: Appending to an existing header
	headers.Set("Content-Type", "text/html")
	assert.Equal(t, "application/json, text/html", headers["content-type"])

	// Test: Case-insensitivity of keys
	headers.Set("CONTENT-TYPE", "text/plain")
	assert.Equal(t, "application/json, text/html, text/plain", headers["content-type"])
}

func TestHeadersGet(t *testing.T) {
	// Test: Getting an existing header
	headers := NewHeaders()
	headers["content-type"] = "application/json"
	value, found := headers.Get("Content-Type")
	assert.True(t, found)
	assert.Equal(t, "application/json", value)

	// Test: Getting a non-existing header
	value, found = headers.Get("User-Agent")
	assert.False(t, found)
	assert.Equal(t, "", value)

	// Test: Case-insensitivity of keys
	headers["user-agent"] = "curl/7.81.0"
	value, found = headers.Get("USER-AGENT")
	assert.True(t, found)
	assert.Equal(t, "curl/7.81.0", value)
}

func TestHeadersOverride(t *testing.T) {
	// Test: Overriding an existing header
	headers := NewHeaders()
	headers.Set("Content-Type", "application/json")
	headers.Override("Content-Type", "text/html")
	assert.Equal(t, "text/html", headers["content-type"])

	// Test: Overriding a non-existing header
	headers.Override("User-Agent", "curl/7.81.0")
	assert.Equal(t, "curl/7.81.0", headers["user-agent"])
}
