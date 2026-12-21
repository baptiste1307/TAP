package main

import (
	"fmt"
	"net"
	"slices"
	"strconv"
	"strings"
)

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

	if *state == "AUTHENTICATED" {
		/* NEXT STEP FOR 'WHO' & 'CHAT' --> respond to client with correct
		messages using world data. dont forget mutex to access world data
		*/
		if cmd == "WHO" {
			playersCount := strconv.Itoa(len(s.connectedUsernames))
			fmt.Fprintf(conn, "OK players=%s\n", playersCount)
			return
		}

		if cmd == "CHAT" {
			argsSplitted := strings.SplitN(args, " ", 2)
			if len(argsSplitted) <= 1 {
				fmt.Fprintf(conn, "ERR missing scope or message\n")
				return
			}

			scope, message := argsSplitted[0], argsSplitted[1]
			scope = strings.ToUpper(scope)
			if scope != "GLOBAL" && scope != "ROOM" && scope != "GROUP" {
				fmt.Fprintf(conn, "ERR invalid scope\n")
				return
			}

			fmt.Fprintf(conn, "OK\n")

			if scope == "GLOBAL" {
				fmt.Fprintf(conn, message)
				return
				// print le message sur toutes les connexions, a tout le monde
			}

			return

			//gerer aussi les scope ROOM. GROUP
		}
	}

	fmt.Fprintf(conn, "ERR invalid command: client not authenticated\n")

	// Other commands (drop, look...)
	return
}
