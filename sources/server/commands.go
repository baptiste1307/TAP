package main

import (
	"encoding/json"
	"fmt"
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

func (s *Server) handleCommand(client *Client, cmd string, args string) {

	if cmd == "CONNECT" {

		// if no username provided in message
		if args == "" {
			fmt.Fprintf(client.conn, "No username provided\n")
			return
		}

		// if player already connected
		if client.state == "AUTHENTICATED" {
			fmt.Fprintf(client.conn, "Forbidden command: you are already connected\n")
			return
		}

		if !s.registerUsername(args) {
			fmt.Fprintf(client.conn, "ERR 201 NAME_IN_USE\n")
			return
		}

		client.state = "AUTHENTICATED"
		// update global username in handleConnection routine (will be used for unregisterUsername)
		client.username = args
		fmt.Fprintf(client.conn, "OK connected\n")
		s.moveTo(s.world.StartRoom, client)
		return
	}

	if cmd == "QUIT" {
		client.state = "TERMINATED"
		fmt.Fprintf(client.conn, "OK bye\n")
		return
	}

	if client.state == "AUTHENTICATED" {
		/* NEXT STEP FOR 'CHAT' --> respond to client with correct
		messages using world data. dont forget mutex to access world data
		*/
		if cmd == "WHO" {
			playersCount := strconv.Itoa(len(s.connectedUsernames))
			report := map[string]any{
				"room":   s.world.Locations[client.currRoom].Players,
				"server": playersCount,
			}

			jsonBytes, err := json.Marshal(report)
			if err != nil {
				fmt.Fprintf(client.conn, "ERR : unable to get JSON for this command.\n")
				return
			}

			fmt.Fprintf(client.conn, "OK %s\n", jsonBytes)
			return
		}

		if cmd == "CHAT" {
			argsSplitted := strings.SplitN(args, " ", 2)
			if len(argsSplitted) <= 1 {
				fmt.Fprintf(client.conn, "ERR missing scope or message\n")
				return
			}

			scope, message := argsSplitted[0], argsSplitted[1]
			scope = strings.ToUpper(scope)
			if scope != "GLOBAL" && scope != "ROOM" && scope != "GROUP" {
				fmt.Fprintf(client.conn, "ERR invalid scope\n")
				return
			}

			fmt.Fprintf(client.conn, "OK\n")

			if scope == "GLOBAL" {
				for i := 0; i < len(s.clients); i++ {
					// Print message on all connections, to every connected client
					// --> only print mess for AUTHENTICATED PLAYERS ??
					fmt.Fprintf(s.clients[i].conn, "EVT %s CHAT %s %s\n", scope, client.username, message)
				}
				return
			}

			if scope == "ROOM" {
				for i := 0; i < len(s.clients); i++ {
					if s.clients[i].currRoom == client.currRoom {
						fmt.Fprintf(s.clients[i].conn, "EVT %s CHAT %s %s\n", scope, client.username, message)
					}
				}
				return
			}

			//gerer aussi le scope GROUP
			return

		}
	}

	fmt.Fprintf(client.conn, "ERR invalid command: client not authenticated\n")

	// Other commands (drop, look...)
	return
}
