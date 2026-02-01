package ws

import (
	"encoding/json"
	"time"

	"github.com/gorilla/websocket"
)

// FUNCTION: readPump
// PURPOSE: Reads inbound WS frames, handles heartbeats, and routes messages.
// INPUT: none (uses client connection).
// OUTPUT: none.
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()
	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})
	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
			}
			break
		}
		var msg inboundMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			continue
		}
		switch msg.Type {
		case "heartbeat":
			c.hub.MarkHeartbeat(c.userID)
		case "send_message":
			c.handleSendMessage(msg)
		case "typing":
			c.handleTyping(msg, true)
		case "typing_stop":
			c.handleTyping(msg, false)
		}
	}
}


