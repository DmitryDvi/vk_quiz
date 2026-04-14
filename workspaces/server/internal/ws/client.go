package ws

import (
	"encoding/json"
	"sync"

	"github.com/fasthttp/websocket"
	"github.com/google/uuid"
)

type Client struct {
	conn   *websocket.Conn
	UserID uuid.UUID
	send   chan []byte
	mu     sync.Mutex
}

func NewClient(conn *websocket.Conn, userID uuid.UUID) *Client {
	return &Client{
		conn:   conn,
		UserID: userID,
		send:   make(chan []byte, 64),
	}
}

func (c *Client) Send(msg Envelope) {
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}
	select {
	case c.send <- data:
	default:
		// Channel full, drop message
	}
}

func (c *Client) ReadPump(handler func(msg Envelope)) {
	defer c.conn.Close()
	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		var env Envelope
		if err := json.Unmarshal(data, &env); err != nil {
			continue
		}
		handler(env)
	}
}

func (c *Client) WritePump() {
	defer c.conn.Close()
	for msg := range c.send {
		c.mu.Lock()
		err := c.conn.WriteMessage(websocket.TextMessage, msg)
		c.mu.Unlock()
		if err != nil {
			return
		}
	}
}

func (c *Client) Close() {
	close(c.send)
}
