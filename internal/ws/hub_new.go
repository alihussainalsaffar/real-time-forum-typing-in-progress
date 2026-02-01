package ws

// NewHub initializes the WebSocket hub with channels and maps.
func NewHub() *Hub {
	return &Hub{
		broadcast:     make(chan []byte),
		register:      make(chan *Client),
		unregister:    make(chan *Client),
		clients:       make(map[*Client]bool),
		clientsByUser: make(map[string]map[*Client]bool),
		presence:      make(map[string]Presence),
	}
}
