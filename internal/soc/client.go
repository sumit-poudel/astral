package soc

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

const (
	WriteWait    = 10 * time.Second
	PongWait     = 60 * time.Second
	PingInterval = (PongWait * 9) / 10
	ReadLimit    = 1024
	MsgBuffer    = 20
)

type Client struct {
	closed atomic.Bool
	Hub    *Hub
	Uid    int
	Handle string
	Conn   *websocket.Conn
	Msg    chan Event
}

func NewClient(hub *Hub, uid int, handle string, conn *websocket.Conn) *Client {
	return &Client{
		Hub:    hub,
		Uid:    uid,
		Handle: handle,
		Conn:   conn,
		Msg:    make(chan Event, MsgBuffer),
	}
}

func (c *Client) TryClose() bool {
	return c.closed.CompareAndSwap(false, true)
}

func (c *Client) ReadPump(ctx context.Context) {
	defer func() {
		if r := recover(); r != nil {
			c.Hub.log.Error("Recovered in ReadPump", "error", r)
		}
		c.closed.Store(true)
		c.Hub.UnRegister(c)
		c.Conn.CloseNow()
	}()
	c.Conn.SetReadLimit(ReadLimit)
	for {
		var msgJson Event
		if err := wsjson.Read(ctx, c.Conn, &msgJson); err != nil {
			if websocket.CloseStatus(err) == websocket.StatusNormalClosure || websocket.CloseStatus(err) == websocket.StatusGoingAway {
				c.Hub.log.Info("Client disconnected", "uid", c.Uid)
				return
			}
			c.Hub.log.Error("Error reading from websocket", "uid", c.Uid, "error", err)
			return
		}
		c.Hub.Route(ctx, c, msgJson)
	}
}

func (c *Client) WritePump(ctx context.Context) {
	ticker := time.NewTicker(PingInterval)
	defer func() {
		ticker.Stop()
		if err := c.Conn.CloseNow(); err != nil {
			c.Hub.log.Error("Error closing websocket connection", "uid", c.Uid, "error", err)
		}
	}()
	for {
		select {
		case <-ctx.Done():
			c.Conn.Close(websocket.StatusGoingAway, "server shutdown")
			return
		case msg := <-c.Msg:
			wctx, cancel := context.WithTimeout(ctx, WriteWait)
			err := wsjson.Write(wctx, c.Conn, msg)
			cancel()
			if err != nil {
				return
			}
		case <-ticker.C:
			pctx, cancel := context.WithTimeout(ctx, PongWait)
			err := c.Conn.Ping(pctx)
			cancel()
			if err != nil {
				return
			}
		}
	}
}
