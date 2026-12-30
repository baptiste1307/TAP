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

func (s *Server) moveTo(destination string, client *Client) {
	if client.currRoom != destination {
		s.removeFromRoom(s.world.Locations[client.currRoom], client.username)
		s.addToRoom(s.world.Locations[destination], client.username)
		client.currRoom = destination
	}
}
