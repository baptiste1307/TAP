package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"slices"
	"strings"
	"sync"
)

type Server struct {
	mu                 sync.Mutex
	connectedUsernames []string
}

func (s *Server) registerUsername(username string) bool {
	// lock Mutex before checking
	s.mu.Lock()
	// always unlock it at end
	defer s.mu.Unlock()

	// if username already connected
	if slices.Contains(s.connectedUsernames, username) {
		return false
	}
	// else this username can connect: add it to slice
	s.connectedUsernames = append(s.connectedUsernames, username)
	return true
}

func (s *Server) unregisterUsername(username string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.connectedUsernames = slices.DeleteFunc(s.connectedUsernames, func(u string) bool {
		return u == username
	})
}

func (s *Server) handleCommand(conn net.Conn, state *string, username *string, cmd string, args string) {

	if cmd == "CONNECT" {

		// if no username provided in message
		if args == "" {
			fmt.Fprintf(conn, "No username provided\n")
			return
		}

		// if player already connected
		if *state == "AUTHENTICATED" {
			fmt.Fprintf(conn, "Forbidden command: you are already connected\n")
			return
		}

		if !s.registerUsername(args) {
			fmt.Fprintf(conn, "ERR 201 NAME_IN_USE\n")
			return
		}

		*state = "AUTHENTICATED"
		// update global username in handleConnection routine (will be used for unregisterUsername)
		*username = args
		fmt.Fprintf(conn, "OK connected\n")
		return
	}

	if cmd == "QUIT" {
		*state = "TERMINATED"
		fmt.Fprintf(conn, "OK bye\n")
		return
	}

	// Other commands (drop, look...)
	return
}

func (s *Server) handleConnection(conn net.Conn) {
	state := "CONNECTED"
	username := ""
	fmt.Fprintf(conn, "OK hello proto=1\n")

	defer conn.Close()
	// if error, or connection lost, or user "QUIT": remove username from connected usernames
	defer func() {
		if username != "" {
			s.unregisterUsername(username)
		}
	}()

	//Scanner to read client messages
	scanner := bufio.NewScanner(conn)

	// While client send lines to read
	for scanner.Scan() {
		line := scanner.Text()         // get line (without \n).
		line = strings.TrimSpace(line) // trim start & end spaces
		if line == "" {
			continue
		}
		message_parts := strings.SplitN(line, " ", 2) // split the messages max 2 times
		cmd := strings.ToUpper(message_parts[0])      // player command should be uppercase
		args := ""
		if len(message_parts) > 1 {
			args = message_parts[1]
		}

		s.handleCommand(conn, &state, &username, cmd, args)
		if state == "TERMINATED" {
			return
		}
	}

	// If connection ended (by client (ex: CTRL+C) or by error)
	state = "TERMINATED"

	if scanner.Err() != nil {
		//recuperer l'erreur et l'afficher a l'user
		return
	}
}

func (s *Server) startServer(addr string) error {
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
		go s.handleConnection(conn)
	}
}

func main() {

	// Create an instance of the 'Server' struct
	srv := &Server{}

	err := srv.startServer(":8080")

	if err != nil {
		log.Fatal(err)
	}
}

//nc localhost 8080
