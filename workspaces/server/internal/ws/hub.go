package ws

import "sync"

type Hub struct {
	mu    sync.RWMutex
	rooms map[string]*Room
}

func NewHub() *Hub {
	return &Hub{rooms: make(map[string]*Room)}
}

func (h *Hub) GetRoom(sessionID string) *Room {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.rooms[sessionID]
}

func (h *Hub) GetOrCreateRoom(sessionID string, factory func() *Room) *Room {
	h.mu.Lock()
	defer h.mu.Unlock()
	if r, ok := h.rooms[sessionID]; ok {
		return r
	}
	r := factory()
	h.rooms[sessionID] = r
	return r
}

func (h *Hub) CreateRoom(sessionID string, room *Room) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.rooms[sessionID] = room
}

func (h *Hub) RemoveRoom(sessionID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.rooms, sessionID)
}
