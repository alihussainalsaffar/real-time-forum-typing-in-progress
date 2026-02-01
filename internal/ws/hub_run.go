package ws


// Run runs the hub event loop (register/unregister/broadcast/presence).
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
			if _, ok := h.clientsByUser[client.userID]; !ok {
				h.clientsByUser[client.userID] = make(map[*Client]bool)
			}
			h.clientsByUser[client.userID][client] = true
			h.markOnline(client.userID)
			h.broadcastPresence(client.userID)
		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
				if userClients, ok := h.clientsByUser[client.userID]; ok {
					delete(userClients, client)
					if len(userClients) == 0 {
						delete(h.clientsByUser, client.userID)
						h.markOffline(client.userID)
						h.broadcastPresence(client.userID)
					}
				}
			}
		case message := <-h.broadcast:
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
		}
	}
}



