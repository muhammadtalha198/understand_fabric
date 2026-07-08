package events

import (
	"sync"
	"time"
)

// EventMessage is the payload pushed to API subscribers.
type EventMessage struct {
	ChaincodeName string      `json:"chaincodeName"`
	EventName     string      `json:"eventName"`
	TransactionID string      `json:"txId"`
	BlockNumber   uint64      `json:"blockNumber"`
	Payload       interface{} `json:"payload"`
	ReceivedAt    string      `json:"receivedAt"`
}

// Hub manages in-memory pub/sub for chaincode events.
type Hub struct {
	mu          sync.RWMutex
	subscribers map[chan EventMessage]struct{}
	cache       map[string][]cachedEvent
	cacheTTL    time.Duration
}

type cachedEvent struct {
	msg EventMessage
	at  time.Time
}

func NewHub() *Hub {
	return &Hub{
		subscribers: make(map[chan EventMessage]struct{}),
		cache:       make(map[string][]cachedEvent),
		cacheTTL:    5 * time.Minute,
	}
}

func (h *Hub) Subscribe() chan EventMessage {
	ch := make(chan EventMessage, 32)
	h.mu.Lock()
	h.subscribers[ch] = struct{}{}
	h.mu.Unlock()
	return ch
}

func (h *Hub) Unsubscribe(ch chan EventMessage) {
	h.mu.Lock()
	if _, ok := h.subscribers[ch]; ok {
		delete(h.subscribers, ch)
		close(ch)
	}
	h.mu.Unlock()
}

func (h *Hub) Publish(msg EventMessage) {
	h.mu.Lock()
	h.cache[msg.TransactionID] = append(h.cache[msg.TransactionID], cachedEvent{
		msg: msg,
		at:  time.Now(),
	})
	h.pruneExpiredLocked()

	for ch := range h.subscribers {
		select {
		case ch <- msg:
		default:
			// Drop when subscriber is slow; stream remains live.
		}
	}
	h.mu.Unlock()
}

// GetByTransaction returns the most recent cached event for a txId.
// If eventName is non-empty, it filters by event name.
func (h *Hub) GetByTransaction(txID string, eventName string) (EventMessage, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.pruneExpiredLocked()

	events := h.cache[txID]
	if len(events) == 0 {
		return EventMessage{}, false
	}
	for i := len(events) - 1; i >= 0; i-- {
		msg := events[i].msg
		if eventName == "" || msg.EventName == eventName {
			return msg, true
		}
	}
	return EventMessage{}, false
}

func (h *Hub) pruneExpiredLocked() {
	cutoff := time.Now().Add(-h.cacheTTL)
	for txID, events := range h.cache {
		keepFrom := 0
		for keepFrom < len(events) && events[keepFrom].at.Before(cutoff) {
			keepFrom++
		}
		if keepFrom >= len(events) {
			delete(h.cache, txID)
			continue
		}
		if keepFrom > 0 {
			h.cache[txID] = events[keepFrom:]
		}
	}
}

func NewMessage(chaincodeName, eventName, txID string, blockNumber uint64, payload interface{}) EventMessage {
	return EventMessage{
		ChaincodeName: chaincodeName,
		EventName:     eventName,
		TransactionID: txID,
		BlockNumber:   blockNumber,
		Payload:       payload,
		ReceivedAt:    time.Now().UTC().Format(time.RFC3339),
	}
}
