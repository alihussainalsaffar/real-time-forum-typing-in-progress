package ws


// Broadcast queues a broadcast message to all connected clients.
func (h *Hub) Broadcast(message []byte) {
	h.broadcast <- message
}

// SendToUsers sends a message to a list of user IDs.
func (h *Hub) SendToUsers(userIDs []string, message []byte) {
	unique := make(map[*Client]bool)
	for _, userID := range userIDs {
		if len(h.clientsByUser[userID]) == 0 {
			continue
		}
		for client := range h.clientsByUser[userID] {
			unique[client] = true
		}
	}
	for client := range unique {
		select {
		case client.send <- message:
		default:
			close(client.send)
			delete(h.clients, client)
			if userClients, ok := h.clientsByUser[client.userID]; ok {
				delete(userClients, client)
				if len(userClients) == 0 {
					delete(h.clientsByUser, client.userID)
				}
			}
		}
	}
}

// SendToUserExceptSession sends a message to all client connections for a user except a session token.
func (h *Hub) SendToUserExceptSession(userID, sessionToken string, message []byte) {
	if h == nil {
		return
	}
	userClients, ok := h.clientsByUser[userID]
	if !ok {
		return
	}
	for client := range userClients {
		if client.sessionToken == sessionToken {
			continue
		}
		select {
		case client.send <- message:
		default:
			close(client.send)
			delete(h.clients, client)
			if userClients, ok := h.clientsByUser[client.userID]; ok {
				delete(userClients, client)
				if len(userClients) == 0 {
					delete(h.clientsByUser, client.userID)
				}
			}
		}
	}
}



