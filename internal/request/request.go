package request

import (
	"errors"
	"io"
	"log"
	"strings"
	"unicode"

	"github.com/WOsaka/httpfromtcp/internal/headers"
)

const bufferSize = 30

const (
	initialized = iota
	parsingHeaders
	done
)

type ParserState int

type Request struct {
	RequestLine RequestLine
	ParserState ParserState
	Headers     headers.Headers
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

		log.Println("buf:", buf[:readToIndex])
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

	return &r, nil
}

func (r *Request) parse(data []byte) (int, error) {
	totalBytesParsed := 0
	for r.ParserState != done {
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
			r.ParserState = done
		}
		return n, nil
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
