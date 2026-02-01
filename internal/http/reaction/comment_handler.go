package reaction

import (
	handlers "real-time-forum/internal/http"
	"encoding/json"
	"net/http"

	"real-time-forum/internal/auth"
	"real-time-forum/internal/models"
)

// ReactToCommentHandler handles POST /api/comments/{id}/reactions: updates reaction and returns counts JSON.
func ReactToCommentHandler(h *handlers.WSHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		commentID := parseReactionTarget(r.URL.Path, "/api/comments/")
		if commentID == "" {
			http.Error(w, "Invalid comment ID", http.StatusBadRequest)
			return
		}
		user, ok := r.Context().Value(auth.UserKey).(*models.User)
		if !ok {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		req, err := decodeReactionRequest(r)
		if err != nil || !isValidReaction(req.Reaction) {
			http.Error(w, "Invalid reaction", http.StatusBadRequest)
			return
		}
		newReaction, err := upsertCommentReaction(commentID, user.ID, req.Reaction)
		if err != nil {
			http.Error(w, "Failed to update reaction", http.StatusInternalServerError)
			return
		}
		likes, dislikes, err := getCommentReactionCounts(commentID)
		if err != nil {
			http.Error(w, "Failed to load reaction counts", http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"comment_id": commentID, "likes": likes, "dislikes": dislikes, "user_reaction": newReaction,
		})
		broadcastCommentReaction(h, commentID, likes, dislikes)
	}
}
