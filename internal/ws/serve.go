package ws

import (
	"encoding/json"
	"net/http"

	"real-time-forum/internal/auth"
)

// ServeWsHub authorizes session cookie, upgrades to WS, registers client, and sends initial snapshots.
func ServeWsHub(hub *Hub, w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_token")
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	user, err := auth.GetUserBySessionToken(cookie.Value)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	client := &Client{
		hub:          hub,
		conn:         conn,
		send:         make(chan []byte, 256),
		userID:       user.ID,
		user:         user,
		sessionToken: cookie.Value,
	}
	client.hub.register <- client

	go client.writePump()
	go client.readPump()

	msg, err := json.Marshal(wsMessage{Type: "user", Payload: user})
	if err != nil {
		return
	}
	client.send <- msg

	if hub != nil {
		snapshot := hub.PresenceSnapshot()
		snapMsg, err := json.Marshal(wsMessage{Type: "presence_snapshot", Payload: snapshot})
		if err == nil {
			client.send <- snapMsg
		}
	}
}


