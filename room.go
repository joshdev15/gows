package gows

import (
	"sync"
)

// RoomManager manages rooms and their connections.
type RoomManager struct {
	rooms map[string]map[*Conn]bool
	mu    sync.RWMutex
}

// NewRoomManager creates a new RoomManager.
func NewRoomManager() *RoomManager {
	return &RoomManager{
		rooms: make(map[string]map[*Conn]bool),
	}
}

// Join adds a connection to a room.
func (rm *RoomManager) Join(room string, conn *Conn) {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	if _, ok := rm.rooms[room]; !ok {
		rm.rooms[room] = make(map[*Conn]bool)
	}
	rm.rooms[room][conn] = true
}

// Leave removes a connection from a room.
func (rm *RoomManager) Leave(room string, conn *Conn) {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	if _, ok := rm.rooms[room]; ok {
		delete(rm.rooms[room], conn)
		if len(rm.rooms[room]) == 0 {
			delete(rm.rooms, room)
		}
	}
}

// BroadcastToRoom sends a message to all connections in a room.
func (rm *RoomManager) BroadcastToRoom(room string, message []byte) {
	rm.mu.RLock()
	defer rm.mu.RUnlock()
	if conns, ok := rm.rooms[room]; ok {
		for conn := range conns {
			// TODO: Handle write errors
			conn.WriteMessage(TextMessage, message)
		}
	}
}
