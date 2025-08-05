package request

import (
	"errors"
	"io"
	"strings"
	"unicode"
)

type Request struct {
	RequestLine RequestLine
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	var request Request

	req, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}

	parts := strings.Split(string(req), "\r\n")

	requestLine, err := parseRequestLine(parts[0])
	if err != nil {
		return nil, err
	}

	request.RequestLine = *requestLine
	return &request, nil
}

func parseRequestLine(rl string) (*RequestLine, error) {
	parts := strings.Split(strings.TrimSpace(rl), " ")
	if len(parts) != 3 {
		return nil, errors.New("request line requires 3 parts")
	}

	methode, target, version := parts[0], parts[1], parts[2]

	for _, c := range methode {
		if !unicode.IsUpper(c) {
			return nil, errors.New("method contains non capital letter")
		}
	}

	vParts := strings.Split(version, "/")
	if len(vParts) != 2 {
		return nil, errors.New("wrong http-version format")
	}
	if vParts[1] != "1.1" {
		return nil, errors.New("only version 1.1 is supported")
	}

	var requestLine RequestLine
	requestLine.Method = methode 
	requestLine.RequestTarget = target
	requestLine.HttpVersion = vParts[1]

	return &requestLine, nil
}
