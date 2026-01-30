package ws

import (
	"encoding/json"

	"real-time-forum/internal/chat"
)

type typingEvent struct {
	ChatID       string `json:"chat_id"`
	FromID       string `json:"from_id"`
	FromNickname string `json:"from_nickname"`
}

// FUNCTION: handleTyping
// PURPOSE: Validates chat participants and forwards typing state to the recipient via WS.
// INPUT: msg (inboundMessage), isTyping (bool).
// OUTPUT: none.
func (c *Client) handleTyping(msg inboundMessage, isTyping bool) {
	if c == nil || c.hub == nil || c.user == nil {
		return
	}
	to := msg.To
	if to == "" {
		to = msg.Payload.To
	}
	chatID := msg.ChatID
	if chatID == "" {
		chatID = msg.Payload.ChatID
	}
	if to == "" || chatID == "" {
		return
	}
	ok, err := chat.IsChatParticipant(chatID, c.userID)
	if err != nil || !ok {
		return
	}
	ok, err = chat.IsChatParticipant(chatID, to)
	if err != nil || !ok {
		return
	}

	payload := typingEvent{
		ChatID:       chatID,
		FromID:       c.userID,
		FromNickname: c.user.Nickname,
	}
	msgType := "typing"
	if !isTyping {
		msgType = "typing_stop"
	}
	msgBytes, err := json.Marshal(wsMessage{Type: msgType, Payload: payload})
	if err != nil {
		return
	}
	c.hub.SendToUsers([]string{to}, msgBytes)
}
