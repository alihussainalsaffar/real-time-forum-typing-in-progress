package comment

import (
	handlers "real-time-forum/internal/http"
	"encoding/json"
	"real-time-forum/internal/models"
)

// broadcastNewComment broadcasts a new comment event to connected clients.
func broadcastNewComment(h *handlers.WSHandler, comment models.Comment) {
	msg := map[string]interface{}{"type": "new_comment", "payload": comment}
	msgBytes, _ := json.Marshal(msg)
	if h != nil && h.Hub != nil {
		h.Hub.Broadcast(msgBytes)
	}
}
