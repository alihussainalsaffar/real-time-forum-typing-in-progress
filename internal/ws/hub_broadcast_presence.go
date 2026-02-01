package ws

import "encoding/json"

// broadcastPresence broadcasts presence updates for a user to all clients.
func (h *Hub) broadcastPresence(userID string) {
	state, ok := h.presence[userID]
	if !ok {
		return
	}
	msg, err := json.Marshal(map[string]interface{}{
		"type": "presence",
		"payload": map[string]interface{}{
			"user_id":   userID,
			"online":    state.Online,
			"last_seen": state.LastSeen,
		},
	})
	if err != nil {
		return
	}
	for client := range h.clients {
		select {
		case client.send <- msg:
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
