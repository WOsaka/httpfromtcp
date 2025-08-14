package server

import (
	"fmt"
	"net"
	"sync/atomic"

	"github.com/WOsaka/httpfromtcp/internal/request"
	"github.com/WOsaka/httpfromtcp/internal/response"
)

type Handler func(w *response.Writer, req *request.Request)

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
	writer := &response.Writer{Writer: conn}

	request, err := request.RequestFromReader(conn)
	if err != nil {
		hErr := &HandlerError{
			StatusCode: response.StatusBadRequest,
			Message:    err.Error(),
		}
		writeError(writer, *hErr)
		return
	}

	s.handler(writer, request)
}

func writeError(w *response.Writer, e HandlerError) error {
	if err := w.WriteStatusLine(e.StatusCode); err != nil {
		return err
	}

	headers := response.GetDefaultHeaders(len(e.Message))
	if err := w.WriteHeaders(headers); err != nil {
		return err
	}
	w.Write([]byte(e.Message))
	return nil
}
