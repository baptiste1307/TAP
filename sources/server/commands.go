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

		if cmd == "GROUP" {
			argsSplitted := strings.SplitN(args, " ", 2)

			if len(argsSplitted) == 0 {
				fmt.Fprintf(client.conn, "ERR : missing action !\n")
			}

			action := argsSplitted[0]
			action = strings.ToUpper(action)

			if action == "CREATE" {
				s.mu.Lock()
				defer s.mu.Unlock()

				newGroup := Group{
					id:      s.nextGroupID,
					leader:  client.username,
					members: []string{client.username},
				}
				s.groups = append(s.groups, &newGroup)
				client.currGroupID = s.nextGroupID
				fmt.Fprintf(client.conn, "OK group=%d", newGroup.id)
				s.nextGroupID++
				return
			}

			if action == "INVITE" {
				// if no username provided after "GROUP INVITE"
				if len(argsSplitted) == 1 {
					fmt.Fprintf(client.conn, "ERR : no username provided !\n")
					return
				}

				usernameToInvite := argsSplitted[1]
				// if username empty or is same as group leader username
				if usernameToInvite == "" || usernameToInvite == client.username {
					fmt.Fprintf(client.conn, "ERR : provide a valid username !\n")
					return
				}

				// iterate on every username of Server
				for i := 0; i < len(s.clients); i++ {
					// if username to invite is found
					if s.clients[i].username == usernameToInvite {
						// send him a message
						fmt.Fprintf(s.clients[i].conn, "EVT GROUP INVITE %s", client.username)
						// Give confirmation to group leader
						fmt.Fprintf(client.conn, "OK\n")
						return
					}
				}
				// else if no such username authentified, warns group leader
				fmt.Fprintf(client.conn, "ERR : username not found among authentified players !\n")
			}

			if action == "JOIN" {
				// if no leader name provided after "GROUP JOIN"
				if len(argsSplitted) == 1 {
					fmt.Fprintf(client.conn, "ERR : no leader name provided !\n")
					return
				}

				leadername := argsSplitted[1]
				// if empty leader name, or it is invited player name
				if leadername == "" || leadername == client.username {
					fmt.Fprintf(client.conn, "ERR : provide a valid leadername !\n")
					return
				}

				// iterate on every group of Server
				for i := 0; i < len(s.groups); i++ {
					// when group we want to join is found
					if s.groups[i].leader == leadername {
						// add invited player name in the group member's list
						s.groups[i].members = append(s.groups[i].members, client.username)
						// update invited player's current group id
						client.currGroupID = s.groups[i].id
						// show us confirmation message
						fmt.Fprintf(client.conn, "OK group=%d", s.groups[i].id)

						// iterate on every member of group we just joined
						for j := 0; j < len(s.groups[i].members[j]); j++ {
							for k := 0; k < len(s.clients); k++ {
								// find this player in clients
								if s.clients[k].username == s.groups[i].members[j] {
									// send him a message saying a player has joined his group
									fmt.Fprintf(s.clients[k].conn, "EVT GROUP JOIN %s", client.username)
								}
							}
						}
					}
				}
			}

			// add GROUP LEAVE, EVT GROUP CHAT. And add  ERR 401 NOT_IN_GROUP, ERR 402 ALREADY_IN_GROUP

			return
		}
		return
	}

	fmt.Fprintf(client.conn, "ERR invalid command: client not authenticated\n")

	// Other commands (drop, look...)
	return
}
