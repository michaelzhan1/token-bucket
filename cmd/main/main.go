package main

import "github.com/michaelzhan1/token-bucket/internal/server"

func main() {
	s := server.NewServer(server.ServerConfig{
		Capacity: 5,
		Rate:     1,
	})

	s.Start(8080)
}
