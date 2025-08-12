package server

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"sync/atomic"

	"github.com/WOsaka/httpfromtcp/internal/request"
	"github.com/WOsaka/httpfromtcp/internal/response"
)

type Handler func(w io.Writer, req *request.Request) *HandlerError

type HandlerError struct {
	Message    string
	StatusCode response.StatusCode
}

type Server struct {
	listener net.Listener
	addr     string
	closed   atomic.Bool
	handler  Handler
}

func Serve(port int, handler Handler) (*Server, error) {
	addr := fmt.Sprintf(":%d", port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("failed to listen: %w", err)
	}
	server := &Server{
		listener: listener,
		addr:     addr,
		handler:  handler,
	}
	go func() {
		fmt.Println("Server listening on", listener.Addr().String())
		server.listen()
	}()
	return server, nil
}

func (s *Server) Close() error {
	s.closed.Store(true)
	return s.listener.Close()
}

func (s *Server) listen() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			if s.closed.Load() {
				return
			}
			fmt.Println("Accept error:", err)
			continue
		}
		go s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()
	request, err := request.RequestFromReader(conn)
	if err != nil {
		hErr := &HandlerError{
			StatusCode: response.StatusBadRequest,
			Message: err.Error(),
		}
		writeError(conn, *hErr)
		return
	}
	buf := &bytes.Buffer{}

	if err := s.handler(buf, request); err != nil {
		writeError(conn, *err)
		return
	}

	// Write the status line
	if err := response.WriteStatusLine(conn, response.StatusOK); err != nil {
		fmt.Println("Error writing status line:", err)
		return
	}

	// Write the headers
	headers := response.GetDefaultHeaders(buf.Len())
	if err := response.WriteHeaders(conn, headers); err != nil {
		fmt.Println("Error writing headers:", err)
		return
	}

	// Write the body
	if _, err := conn.Write(buf.Bytes()); err != nil {
		fmt.Println("Error writing body:", err)
		return
	}
}

func writeError(w io.Writer, e HandlerError) error {
	if err := response.WriteStatusLine(w, response.StatusCode(e.StatusCode)); err != nil {
		return err
	}

	headers := response.GetDefaultHeaders(len(e.Message))
	if err := response.WriteHeaders(w, headers); err != nil {
		return err
	}
	w.Write([]byte(e.Message))
	return nil
}
