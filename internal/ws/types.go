package ws

import (
	"real-time-forum/internal/models"

	"github.com/gorilla/websocket"
)

// Client is a middleman between the websocket connection and the hub.
type Client struct {
	hub *Hub

	conn *websocket.Conn
	send chan []byte

	userID string
	user   *models.User
	sessionToken string
}

// wsMessage is the wire format for WS payloads.
type wsMessage struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

type inboundPayload struct {
	To       string `json:"to,omitempty"`
	Body     string `json:"body,omitempty"`
	ClientID string `json:"client_id,omitempty"`
	// FUNCTION: inbound-typing-payload
	// PURPOSE: Carries chat context for typing events from client to server.
	// INPUT: chat_id sent from the typing client.
	// OUTPUT: Available to WS routing for typing events.
	ChatID   string `json:"chat_id,omitempty"`
}

type inboundMessage struct {
	Type     string         `json:"type"`
	To       string         `json:"to,omitempty"`
	Body     string         `json:"body,omitempty"`
	ClientID string         `json:"client_id,omitempty"`
	// FUNCTION: inbound-typing-message
	// PURPOSE: Supports typing events at the top level when payload is absent.
	// INPUT: chat_id sent from the typing client.
	// OUTPUT: Available to WS routing for typing events.
	ChatID   string         `json:"chat_id,omitempty"`
	Payload  inboundPayload `json:"payload"`
}
