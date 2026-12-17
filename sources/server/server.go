package main

import (
	"log"
	"net"
)

func handleConnection(conn net.Conn) {
	defer conn.Close()
}

func startServer(addr string) error {
	// Listen function creates server
	ln, err := net.Listen("tcp", addr)

	if err != nil {
		return err
	}

	defer ln.Close()

	// infinite loop (no conditions)
	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		/* dedicated go routine to handle connection
		so the server can simultaneously handle multiple
		clients connections requests
		*/
		go handleConnection(conn)
	}
}

func main() {
	err := startServer(":8080")

	if err != nil {
		log.Fatal(err)
	}
}
