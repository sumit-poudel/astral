package soc

import (
	"encoding/json"
	"time"
)

const (
	EvtSendMessage = "send_message"
)

type Event struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type Message struct {
	Handle string `json:"handle"`
	Msg    string `json:"message"`
}

type SavedMessage struct {
	From      int32
	ToUid     int32
	ToHandle  string
	RoomID    string
	MessageID int64
	Message   string
	CreatedAt time.Time
}

type OutBoundMessage struct {
	To        string    `json:"to"`
	From      string    `json:"from"`
	RoomID    string    `json:"roomid"`
	MessageID int64     `json:"messageid"`
	Msg       string    `json:"message"`
	Time      time.Time `json:"time"`
}

func (e Event) Decode(v any) error {
	return json.Unmarshal(e.Payload, v)
}

func PrepareOutBoundMessage(fromHandle string, saved SavedMessage) (Event, error) {
	b, err := json.Marshal(OutBoundMessage{
		To:        saved.ToHandle,
		From:      fromHandle,
		RoomID:    saved.RoomID,
		MessageID: saved.MessageID,
		Msg:       saved.Message,
		Time:      saved.CreatedAt.UTC(),
	})
	if err != nil {
		return Event{}, err
	}
	return Event{Type: EvtSendMessage, Payload: b}, nil
}
