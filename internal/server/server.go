package server

import (
	"fmt"
	"io"
	"net"

	"github.com/michaelzhan1/token-bucket/internal/tokenbucket"
)

// Server is a new server
type Server struct {
	tb *tokenbucket.TokenBucket
}

// ServerConfig is the config object for creating a server
type ServerConfig struct {
	Capacity float64
	Rate     float64 // per second
}

// NewServer returns a new server
func NewServer(config ServerConfig) *Server {
	return &Server{
		tb: tokenbucket.NewTokenBucket(config.Capacity, config.Rate),
	}
}

// Start starts a server
func (s *Server) Start(port int) error {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return err
	}
	defer listener.Close()

	fmt.Println("Listening on TCP port 8080...")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Printf("Connection error: %v", err)
			continue
		}

		go s.handler(conn)
	}
}

// handler logs the input content.
func (s *Server) handler(conn net.Conn) {
	defer conn.Close()

	buf := make([]byte, 1024)

	for {
		n, err := conn.Read(buf)
		if s.tb.Allow() {
			if n > 0 {
				fmt.Printf("Received: %s", buf[:n])
			}
		} else {
			conn.Write([]byte("You are currently rate limited.\n"))
		}

		if err != nil {
			if err != io.EOF {
				fmt.Println(err)
			}
			return
		}
	}
}
