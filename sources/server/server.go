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
	clientByUsername   map[string]*Client
	groups             []*Group
	nextGroupID        int
}

type Group struct {
	id      int
	leader  string
	members []*Client
}

type Client struct {
	conn     net.Conn
	state    string
	username string
	currRoom string
	group    *Group
}

func (s *Server) unregisterUsername(client *Client) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.connectedUsernames = slices.DeleteFunc(s.connectedUsernames, func(u string) bool {
		return u == client.username
	})
	delete(s.clientByUsername, client.username)
}

func (s *Server) registerClient(conn net.Conn) *Client {
	s.mu.Lock()
	defer s.mu.Unlock()

	client := Client{
		conn:     conn,
		state:    "CONNECTED",
		username: "",
		currRoom: "",
	}

	s.clients = append(s.clients, &client)

	return &client
}

func (s *Server) unregisterClient(client *Client) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.clients = slices.DeleteFunc(s.clients, func(c *Client) bool {
		return c == client
	})
}

func (s *Server) handleConnection(conn net.Conn) {
	client := s.registerClient(conn)

	// if error, or connection lost, or user "QUIT": remove username from connected usernames
	defer func() {
		s.unregisterClient(client)
		if client.username != "" {
			s.unregisterUsername(client)
		}
		s.removeFromRoom(s.world.Locations[client.currRoom], client.username)
		if client.group != nil {
			s.handleGroupLeave(client)
		}
		conn.Close()
	}()

	fmt.Fprintf(conn, "OK hello proto=1\n")
	scanner := bufio.NewScanner(conn) //Scanner to read client messages

	// While client send lines to read
	for scanner.Scan() {
		line := scanner.Text()         // get line (without \n).
		line = strings.TrimSpace(line) // trim start & end spaces
		if line == "" {
			continue
		}

		cmd, args := parseCommand(line)
		s.handleCommand(client, cmd, args)
		if client.state == "TERMINATED" {
			return
		}
	}

	// If connection ended (by client (ex: CTRL+C) or by error)
	client.state = "TERMINATED"
	return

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
	srv := &Server{world: world, nextGroupID: 0, clientByUsername: make(map[string]*Client)}

	err = srv.startServer(":8080")

	if err != nil {
		log.Fatal(err)
	}

}

//nc localhost 8080
