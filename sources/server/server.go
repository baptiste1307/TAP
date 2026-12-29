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
	world              *World
	clients            []*Client
	nextGroupID        int
	groups             []*Group
}

type Group struct {
	id      int
	leader  string
	members []string
}

type Client struct {
	conn        net.Conn
	state       string
	username    string
	currRoom    string
	currGroupID int
}

func (s *Server) unregisterUsername(username string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.connectedUsernames = slices.DeleteFunc(s.connectedUsernames, func(u string) bool {
		return u == username
	})
}

func (s *Server) registerClient(client *Client) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.clients = append(s.clients, client)
}

func (s *Server) unregisterClient(client *Client) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.clients = slices.DeleteFunc(s.clients, func(c *Client) bool {
		return c == client
	})
}

func (s *Server) handleConnection(conn net.Conn) {
	client := Client{
		conn:     conn,
		state:    "CONNECTED",
		username: "",
		currRoom: "",
	}
	s.registerClient(&client)

	fmt.Fprintf(conn, "OK hello proto=1\n")

	defer conn.Close()
	// if error, or connection lost, or user "QUIT": remove username from connected usernames
	defer func() {
		if client.username != "" {
			s.unregisterUsername(client.username)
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

		s.handleCommand(&client, cmd, args)
		if client.state == "TERMINATED" {
			s.unregisterClient(&client)
			return
		}
	}

	// If connection ended (by client (ex: CTRL+C) or by error)
	client.state = "TERMINATED"
	s.unregisterClient(&client)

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

	world, err := LoadWorld("data/world.yaml")

	if err != nil {
		log.Fatal(err)
	}

	// Create an instance of the Server struct
	srv := &Server{world: world, nextGroupID: 0}

	err = srv.startServer(":8080")

	if err != nil {
		log.Fatal(err)
	}

}

//nc localhost 8080
