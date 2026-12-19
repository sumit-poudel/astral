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
	To  int    `json:"to"`
	Msg string `json:"message"`
}

type OutBoundMessage struct {
	To   int       `json:"to"`
	Msg  string    `json:"message"`
	Time time.Time `json:"time"`
}

func (e Event) Decode(v any) error {
	return json.Unmarshal(e.Payload, v)
}

func PrepareOutBoundMessage(p Message) (Event, error) {
	b, err := json.Marshal(OutBoundMessage{
		To:   p.To,
		Msg:  p.Msg,
		Time: time.Now().UTC(),
	})
	if err != nil {
		return Event{}, err
	}
	return Event{Type: "send_message", Payload: b}, nil
}
