package ws

import "encoding/json"

// handleSendMessage rejects WS send_message and returns an error payload.
func (c *Client) handleSendMessage(msg inboundMessage) {
	c.sendError("send_message disabled; use HTTP")
}

// sendError sends an error payload to the WebSocket client.
func (c *Client) sendError(msg string) {
	errPayload, _ := json.Marshal(wsMessage{Type: "error", Payload: msg})
	c.send <- errPayload
}
