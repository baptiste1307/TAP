package main

import (
	"slices"
)

func (s *Server) removeFromRoom(room *Location, username string) {
	if room == nil {
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	room.Players = slices.DeleteFunc(room.Players, func(p string) bool {
		return p == username
	})
}

func (s *Server) addToRoom(room *Location, username string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	room.Players = append(room.Players, username)
}

func (s *Server) moveTo(destination *Location, client *Client) {
	if destination == nil {
		return
	}

	if client.room != destination {
		s.removeFromRoom(client.room, client.username)
		s.addToRoom(destination, client.username)
		client.room = destination
	}
}
