package soc

import (
	"log/slog"
	"sync"

	"github.com/coder/websocket"
)

type Hub struct {
	mu      sync.RWMutex
	clients map[int]map[*Client]bool
	log     *slog.Logger
}

func NewHub(log *slog.Logger) *Hub {
	return &Hub{
		clients: make(map[int]map[*Client]bool),
		log:     log,
	}
}

func (hub *Hub) Register(client *Client) {
	hub.mu.Lock()
	defer hub.mu.Unlock()
	set := hub.clients[client.Uid]
	if set == nil {
		set = make(map[*Client]bool)
		hub.clients[client.Uid] = set
	}
	set[client] = true
}

func (hub *Hub) UnRegister(client *Client) {
	hub.mu.Lock()
	defer hub.mu.Unlock()
	if set := hub.clients[client.Uid]; set != nil {
		delete(set, client)
		if len(set) == 0 {
			delete(hub.clients, client.Uid)
		}
	}
}

func (hub *Hub) Route(client *Client, evt Event) {
	switch evt.Type {
	case EvtSendMessage:
		var paylod Message
		if err := evt.Decode(&paylod); err != nil {
			hub.log.Error("Failed to decode payload", "error", err)
			return
		}
		outbound, err := PrepareOutBoundMessage(paylod)
		if err != nil {
			hub.log.Error("Failed to prepare outbound message", "error", err)
			return
		}
		hub.sendToUser(paylod.To, outbound)
	default:
		client.Conn.Close(websocket.StatusUnsupportedData, "unsupported event type")
	}
}

func (hub *Hub) sendToUser(userID int, msg Event) {
	hub.mu.RLock()
	defer hub.mu.RUnlock()
	for c := range hub.clients[userID] {
		select {
		case c.Msg <- msg:
		default:
			go hub.evict(c)
		}
	}
}

func (hub *Hub) Broadcast(msg Event) {
	hub.mu.RLock()
	defer hub.mu.RUnlock()
	for _, client := range hub.clients {
		for c := range client {
			select {
			case c.Msg <- msg:
			default:
				go hub.evict(c)
			}
		}
	}
}

func (hub *Hub) evict(client *Client) {
	if !client.TryClose() {
		return
	}
	hub.UnRegister(client)
	hub.log.Info("Evicting client due to slow consumer", "uid", client.Uid)
	client.Conn.Close(websocket.StatusPolicyViolation, "slow consumer")
}
