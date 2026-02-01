package post

import (
	handlers "real-time-forum/internal/http"
	"encoding/json"
	"real-time-forum/internal/models"
)

// broadcastNewPost broadcasts a new post event to connected clients.
func broadcastNewPost(h *handlers.WSHandler, post models.Post) {
	msg := map[string]interface{}{"type": "new_post", "payload": post}
	msgBytes, _ := json.Marshal(msg)
	if h != nil && h.Hub != nil {
		h.Hub.Broadcast(msgBytes)
	}
}
