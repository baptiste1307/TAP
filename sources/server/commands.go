package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func parseCommand(rawInput string) (cmd string, args string) {
	cmd, rest, _ := strings.Cut(rawInput, " ")
	cmd = strings.ToUpper(cmd)
	args = strings.TrimSpace(rest)

	// For double word commands (ex: GROUP JOIN <username> or CHAT GLOBAL <message>)
	if (cmd == "GROUP" || cmd == "CHAT") && args != "" {
		action, actionArgs, _ := strings.Cut(args, " ")
		cmd = cmd + " " + strings.ToUpper(action)
		args = strings.TrimSpace(actionArgs)
	}

	return cmd, args
}

func (s *Server) registerUsername(client *Client, username string) bool {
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
	s.clientByUsername[username] = client
	return true
}

func (s *Server) handleConnect(client *Client, args string) {
	username := args

	// if no username provided in message
	if username == "" {
		fmt.Fprintf(client.conn, "ERR no username provided\n")
		return
	}

	// if player already connected
	if client.state == "AUTHENTICATED" {
		fmt.Fprintf(client.conn, "ERR already connected\n")
		return
	}

	if !s.registerUsername(client, username) {
		fmt.Fprintf(client.conn, "ERR 201 NAME_IN_USE\n")
		return
	}

	client.state = "AUTHENTICATED"
	// update global username in handleConnection routine (will be used for unregisterUsername)
	client.username = username
	fmt.Fprintf(client.conn, "OK connected\n")
	s.moveTo(s.world.StartRoom, client)
	return
}

func (s *Server) handleQuit(client *Client) {
	client.state = "TERMINATED"
	fmt.Fprintf(client.conn, "OK bye\n")
	return
}

func (s *Server) handleLook(client *Client) {
	s.mu.Lock()
	defer s.mu.Unlock()

	loc, ok := s.world.Locations[client.roomID]
	if !ok || loc == nil {
		fmt.Fprintf(client.conn, "ERR unknown room\n")
		return
	}

	players := loc.Players
	if players == nil {
		players = []string{}
	}

	items := loc.Items
	if items == nil {
		items = []string{}
	}

	npcs := []string{}

	for _, spawn := range loc.Spawns {
		for i := 0; i < spawn.Count; i++ {
			npcs = append(npcs, spawn.NPCType)
		}
	}

	report := map[string]any{
		"room": map[string]any{
			"id":          client.roomID,
			"name":        loc.Name,
			"description": loc.Description,
			"exits":       loc.Exits,
		},
		"players": players,
		"items":   items,
		"npcs":    npcs,
	}

	jsonBytes, err := json.Marshal(report)
	if err != nil {
		fmt.Fprintf(client.conn, "ERR unable to get JSON for this command.\n")
		return
	}

	fmt.Fprintf(client.conn, "OK %s\n", jsonBytes)
	return
}

func (s *Server) handleWho(client *Client) {
	s.mu.Lock()
	defer s.mu.Unlock()

	loc, ok := s.world.Locations[client.roomID]
	if !ok || loc == nil {
		fmt.Fprintf(client.conn, "ERR unknown room\n")
		return
	}

	playersCount := strconv.Itoa(len(s.connectedUsernames))
	report := map[string]any{
		"room":   loc.Players,
		"server": playersCount,
	}

	jsonBytes, err := json.Marshal(report)
	if err != nil {
		fmt.Fprintf(client.conn, "ERR unable to get JSON for this command.\n")
		return
	}

	fmt.Fprintf(client.conn, "OK %s\n", jsonBytes)
	return
}

func (s *Server) handleChat(client *Client, cmd string, args string) {
	message := args
	s.mu.Lock()
	defer s.mu.Unlock()

	if message == "" {
		fmt.Fprintf(client.conn, "ERR empty message\n")
		return
	}

	switch cmd {
	case "CHAT GLOBAL":
		for _, c := range s.clients {
			if c.state == "AUTHENTICATED" {
				// Print message to every connected player
				fmt.Fprintf(c.conn, "EVT GLOBAL CHAT %s %s\n", client.username, message)
			}
		}
		fmt.Fprintf(client.conn, "OK\n")
		return

	case "CHAT ROOM":
		for _, c := range s.clients {
			if c.state == "AUTHENTICATED" && c.roomID == client.roomID {
				fmt.Fprintf(c.conn, "EVT ROOM CHAT %s %s\n", client.username, message)
			}
		}
		fmt.Fprintf(client.conn, "OK\n")
		return

	case "CHAT GROUP":
		if client.group == nil {
			fmt.Fprintf(client.conn, "ERR 401 NOT_IN_GROUP\n")
			return
		}

		for _, member := range client.group.members {
			if member.state == "AUTHENTICATED" {
				fmt.Fprintf(member.conn, "EVT GROUP CHAT %s %s\n", client.username, message)
			}
		}
		fmt.Fprintf(client.conn, "OK\n")
		return
	}
}

func (s *Server) handleGroupCreate(client *Client) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if client.group != nil {
		fmt.Fprintf(client.conn, "ERR 402 ALREADY_IN_GROUP\n")
		return
	}

	newGroup := Group{
		id:      s.nextGroupID,
		leader:  client.username,
		members: []*Client{client},
	}
	s.groups = append(s.groups, &newGroup)
	client.group = &newGroup
	fmt.Fprintf(client.conn, "OK group=%d\n", client.group.id)
	s.nextGroupID++
	return
}

func (s *Server) handleGroupInvite(client *Client, args string) {
	usernameToInvite := args
	s.mu.Lock()
	defer s.mu.Unlock()

	if client.group == nil {
		fmt.Fprintf(client.conn, "ERR 401 NOT_IN_GROUP\n")
		return
	}

	// quickly find corresponding client to invite
	target, ok := s.clientByUsername[usernameToInvite]

	if !ok {
		fmt.Fprintf(client.conn, "ERR username not found\n")
		return
	}

	if target.group != nil {
		fmt.Fprintf(client.conn, "ERR 402 ALREADY_IN_GROUP\n")
		return
	}

	// Else if player found and not already in a group -> send him a message
	fmt.Fprintf(target.conn, "EVT GROUP INVITE %s\n", client.username)
	// Give confirmation to group leader
	fmt.Fprintf(client.conn, "OK\n")

}

func (s *Server) handleGroupJoin(client *Client, args string) {
	leadername := args
	s.mu.Lock()
	defer s.mu.Unlock()

	if client.group != nil {
		fmt.Fprintf(client.conn, "ERR 402 ALREADY_IN_GROUP\n")
		return
	}

	target, ok := s.clientByUsername[leadername]

	if !ok {
		fmt.Fprintf(client.conn, "ERR leadername not found\n")
		return
	}

	// if leadername not in a group
	if target.group == nil {
		fmt.Fprintf(client.conn, "ERR 401 NOT_IN_GROUP\n")
		return
	}

	// add invited player name in the group member's list
	target.group.members = append(target.group.members, client)
	// update invited player's group
	client.group = target.group
	// show us confirmation message
	fmt.Fprintf(client.conn, "OK group=%d\n", client.group.id)

	// iterate on every member of group we just joined
	for _, member := range client.group.members {
		// notify every member of this group
		fmt.Fprintf(member.conn, "EVT GROUP JOIN %s\n", client.username)
	}
	return
}

func (s *Server) handleGroupLeave(client *Client) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if client.group == nil {
		fmt.Fprintf(client.conn, "ERR 401 NOT_IN_GROUP\n")
		return
	}

	// iterate on every member of group we want to quit
	for _, member := range client.group.members {
		// notify every member of this group
		fmt.Fprintf(member.conn, "EVT GROUP LEAVE %s\n", client.username)
	}

	fmt.Fprintf(client.conn, "OK\n")
	client.group.members = slices.DeleteFunc(client.group.members, func(c *Client) bool {
		return c == client
	})
	client.group = nil
	return
}

func (s *Server) handleCommand(client *Client, cmd string, args string) {

	// commands for every client
	switch cmd {
	case "CONNECT":
		s.handleConnect(client, args)
		return

	case "QUIT":
		s.handleQuit(client)
		return
	}

	if client.state != "AUTHENTICATED" {
		fmt.Fprintf(client.conn, "ERR client not authenticated\n")
		return
	}

	// commands only for authentified players
	switch cmd {
	case "LOOK":
		s.handleLook(client)
		return

	case "WHO":
		s.handleWho(client)
		return

	case "CHAT GLOBAL", "CHAT GROUP", "CHAT ROOM":
		s.handleChat(client, cmd, args)
		return

	case "GROUP CREATE":
		s.handleGroupCreate(client)
		return

	case "GROUP INVITE":
		s.handleGroupInvite(client, args)
		return

	case "GROUP JOIN":
		s.handleGroupJoin(client, args)
		return

	case "GROUP LEAVE":
		s.handleGroupLeave(client)
		return

	default:
		fmt.Fprintf(client.conn, "ERR invalid command\n")
		return
	}
}
