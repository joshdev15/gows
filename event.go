package gows

import (
	"encoding/json"
	"sync"
)

// EventHandler is a function that handles an event.
type EventHandler func(data interface{})

// EventManager manages event handlers.
type EventManager struct {
	handlers map[string]EventHandler
	mu       sync.RWMutex
}

// NewEventManager creates a new EventManager.
func NewEventManager() *EventManager {
	return &EventManager{
		handlers: make(map[string]EventHandler),
	}
}

// On registers an event handler for a specific event.
func (em *EventManager) On(event string, handler EventHandler) {
	em.mu.Lock()
	defer em.mu.Unlock()
	em.handlers[event] = handler
}

// Emit triggers an event handler for a specific event.
func (em *EventManager) Emit(event string, data interface{}) {
	em.mu.RLock()
	defer em.mu.RUnlock()
	if handler, ok := em.handlers[event]; ok {
		handler(data)
	}
}

// EventMessage represents the structure of an event message.
type EventMessage struct {
	Event string      `json:"event"`
	Data  interface{} `json:"data"`
}

// HandleMessage processes a raw message and triggers the corresponding event.
func (em *EventManager) HandleMessage(message []byte) error {
	var eventMsg EventMessage
	if err := json.Unmarshal(message, &eventMsg); err != nil {
		return err
	}
	em.Emit(eventMsg.Event, eventMsg.Data)
	return nil
}
