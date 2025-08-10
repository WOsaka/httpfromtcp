package request

import (
	"errors"
	"io"
	// "log"
	"strconv"
	"strings"
	"unicode"

	"github.com/WOsaka/httpfromtcp/internal/headers"
)

const bufferSize = 8

const (
	initialized = iota
	parsingHeaders
	parsingBody
	done
)

type ParserState int

type Request struct {
	RequestLine RequestLine
	ParserState ParserState
	Headers     headers.Headers
	Body		[]byte
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	r := Request{
		ParserState: initialized,
		Headers:     headers.NewHeaders(),
	}
	buf := make([]byte, bufferSize)
	readToIndex := 0

	for r.ParserState != done {
		if len(buf) <= readToIndex {
			tmpBuf := make([]byte, len(buf)*2)
			_ = copy(tmpBuf, buf)
			buf = tmpBuf
		}

		numBytesRead, err := reader.Read(buf[readToIndex:])
		if err != nil {
			if errors.Is(err, io.EOF) {
				r.ParserState = done
				break
			}
			return nil, err
		}
		readToIndex += numBytesRead

		numBytesParsed, err := r.parse(buf[:readToIndex])
		if err != nil {
			return nil, err
		}
		if numBytesParsed > 0 {
			size := bufferSize
			if len(buf) - numBytesParsed > bufferSize {
				size = len(buf) - numBytesParsed
			}
			tmpBuf := make([]byte, size)
			_ = copy(tmpBuf, buf[numBytesParsed:])
			buf = tmpBuf
		}
		readToIndex -= numBytesParsed
	}

	// Case Content-Length > length of Body
	cl, found := r.Headers.Get("Content-Length")	
	if found {
		contentLength, err := strconv.Atoi(cl)
		if err != nil {
			return nil, err
		}
		if contentLength > len(r.Body) {
			return nil, errors.New("body is smaller than content length")
		}
	}

	return &r, nil
}

func (r *Request) parse(data []byte) (int, error) {
	totalBytesParsed := 0
	for r.ParserState != done {
		// log.Println("data:", data[totalBytesParsed:])
		n, err := r.parseSingle(data[totalBytesParsed:])
		if err != nil {
			return 0, err
		}
		if n == 0 {
			return totalBytesParsed, nil
		}
		totalBytesParsed += n
	}
	return totalBytesParsed, nil
}

func (r *Request) parseSingle(data []byte) (int, error) {
	switch r.ParserState {
	case initialized:
		n, err := r.parseRequestLine(data)
		if err != nil {
			return 0, err
		}
		if n == 0 {
			return 0, nil
		}
		r.ParserState = parsingHeaders
		// log.Println("finished parsing request line")
		return n, nil
	case parsingHeaders:
		n, finished, err := r.Headers.Parse(data)
		if err != nil {
			return 0, err
		}
		if n == 0 {
			return 0, nil
		}
		if finished {
			r.ParserState = parsingBody
		}
		// log.Println("finished parsing headers")
		return n, nil
	case parsingBody:
		cl, found := r.Headers.Get("Content-Length")
		if !found {
			r.ParserState = done
			return 0, nil
		}
		contentLength, err := strconv.Atoi(cl)
		if err != nil {
			return 0, err
		}
		r.Body = append(r.Body, data...)
		if len(r.Body) > contentLength {
			return 0, errors.New("lenght of Body is greater than Content-Length")
		}
		if len(r.Body) < contentLength {
			return len(data), nil
		}
		if len(r.Body) == contentLength {
			r.ParserState = done
		}
		// log.Println("finished parsing body")
		return len(data), nil
	case done:
		return 0, errors.New("error: trying to read data in a done state")
	default:
		return 0, errors.New("error: unknown state")
	}
}

func (r *Request) parseRequestLine(data []byte) (int, error) {
	if !strings.Contains(string(data), "\r\n") {
		return 0, nil
	}

	parts := strings.Split(string(data), "\r\n")
	rl := parts[0]

	n := len(rl) + len("\r\n")

	rlParts := strings.Split(strings.TrimSpace(rl), " ")
	if len(rlParts) != 3 {
		return 0, errors.New("request line requires 3 parts")
	}

	methode, target, version := rlParts[0], rlParts[1], rlParts[2]

	for _, c := range methode {
		if !unicode.IsUpper(c) {
			return 0, errors.New("method contains non capital letter")
		}
	}

	vParts := strings.Split(version, "/")
	if len(vParts) != 2 {
		return 0, errors.New("wrong http-version format")
	}
	if vParts[1] != "1.1" {
		return 0, errors.New("only version 1.1 is supported")
	}

	requestLine := RequestLine{
		Method:        methode,
		RequestTarget: target,
		HttpVersion:   vParts[1],
	}
	r.RequestLine = requestLine

	return n, nil
}
