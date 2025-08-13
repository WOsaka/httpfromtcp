package headers

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

type Headers map[string]string

const CRLF = "\r\n"

func NewHeaders() Headers {
	return Headers{}
}

func (h Headers) Get(key string) (string, bool) {
	key = strings.ToLower(key)
	value, found := h[key]
	return value, found
}

func (h Headers) Set(key, value string) {
	key = strings.ToLower(key)
	v, found := h.Get(key)
	if found {
		h[key] = fmt.Sprintf("%s, %s", v, value)
	} else {
		h[key] = value
	}
}

func (h Headers) Override(key, value string) {
	key = strings.ToLower(key)
	h[key] = value
}

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	if !strings.Contains(string(data), CRLF) {
		return 0, false, nil
	}
	if strings.HasPrefix(string(data), CRLF) {
		return len(CRLF), true, nil
	}
	header := strings.Split(string(data), CRLF)[0]
	n = len(header) + len(CRLF)
	headerFields := strings.Fields(header)
	if len(headerFields) != 2 {
		return 0, false, errors.New("invalid header format: expected 'key: value' format")
	}
	key, err := parseFieldName(headerFields[0])
	if err != nil {
		return 0, false, err
	}
	value := headerFields[1]
	h.Set(key, value)
	return n, false, nil
}

func parseFieldName(fn string) (string, error) {
	key, found := strings.CutSuffix(fn, ":")
	if !found {
		return "", errors.New("field name must contain ':'")
	}
	if len(key) < 1 {
		return "", errors.New("field-name must have length of at least 1")
	}

	key = strings.ToLower(key)

	specialChars := []rune{'!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~'}
	for _, letter := range key {
		if unicode.IsDigit(letter) ||
			unicode.IsLetter(letter) || containsRune(specialChars, letter) {
			continue
		}
		return "", errors.New("invalid character in field-name")
	}
	return key, nil
}

func containsRune(slice []rune, r rune) bool {
	for _, v := range slice {
		if r == v {
			return true
		}
	}
	return false
}
