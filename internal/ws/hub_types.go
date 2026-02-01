package ws

import "time"

type Presence struct {
	Online   bool      `json:"online"`
	LastSeen time.Time `json:"last_seen"`
}

// Hub maintains the set of active clients and broadcasts messages to the clients.
type Hub struct {
	clients map[*Client]bool

	clientsByUser map[string]map[*Client]bool

	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client

	presence map[string]Presence
}
