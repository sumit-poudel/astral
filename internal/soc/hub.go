package soc

import (
	"context"
	"log/slog"
	"sync"

	"github.com/coder/websocket"
)

type MessageSaver func(ctx context.Context, from int32, toHandle string, message string) (SavedMessage, error)

type Hub struct {
	mu      sync.RWMutex
	clients map[int]map[*Client]bool
	log     *slog.Logger
	saver   MessageSaver
}

func NewHub(log *slog.Logger, saver MessageSaver) *Hub {
	return &Hub{
		clients: make(map[int]map[*Client]bool),
		log:     log,
		saver:   saver,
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

func (hub *Hub) Route(ctx context.Context, client *Client, evt Event) {
	switch evt.Type {
	case EvtSendMessage:
		var payload Message
		if err := evt.Decode(&payload); err != nil {
			hub.log.Error("Failed to decode payload", "error", err)
			return
		}
		saved, err := hub.saver(ctx, int32(client.Uid), payload.Handle, payload.Msg)
		if err != nil {
			hub.log.Error("Failed to save message", "from", client.Uid, "to", payload.Handle, "error", err)
			return
		}
		outbound, err := PrepareOutBoundMessage(client.Handle, saved)
		if err != nil {
			hub.log.Error("Failed to prepare outbound message", "error", err)
			return
		}
		hub.sendToUser(int(saved.From), outbound)
		hub.sendToUser(int(saved.ToUid), outbound)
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
