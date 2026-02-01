package reaction

import (
	handlers "real-time-forum/internal/http"
	"encoding/json"
)

// broadcastPostReaction broadcasts post reaction counts over WebSocket.
func broadcastPostReaction(h *handlers.WSHandler, postID string, likes int, dislikes int) {
	msg := map[string]interface{}{
		"type": "post_reaction_update",
		"payload": map[string]interface{}{
			"post_id": postID, "likes": likes, "dislikes": dislikes,
		},
	}
	if h != nil && h.Hub != nil {
		if msgBytes, err := json.Marshal(msg); err == nil {
			h.Hub.Broadcast(msgBytes)
		}
	}
}

// broadcastCommentReaction broadcasts comment reaction counts over WebSocket.
func broadcastCommentReaction(h *handlers.WSHandler, commentID string, likes int, dislikes int) {
	msg := map[string]interface{}{
		"type": "comment_reaction_update",
		"payload": map[string]interface{}{
			"comment_id": commentID, "likes": likes, "dislikes": dislikes,
		},
	}
	if h != nil && h.Hub != nil {
		if msgBytes, err := json.Marshal(msg); err == nil {
			h.Hub.Broadcast(msgBytes)
		}
	}
}
