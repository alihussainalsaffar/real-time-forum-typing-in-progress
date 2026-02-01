package comment

import (
	"time"

	"real-time-forum/internal/models"

	"github.com/gofrs/uuid"
)

// buildComment builds a Comment model from input and user.
func buildComment(user *models.User, postID string, content string) (models.Comment, error) {
	commentID, err := uuid.NewV4()
	if err != nil {
		return models.Comment{}, err
	}
	return models.Comment{
		ID:           commentID.String(),
		PostID:       postID,
		UserID:       user.ID,
		Content:      content,
		CreatedAt:    time.Now(),
		Author:       user.Nickname,
		Likes:        0,
		Dislikes:     0,
		UserReaction: 0,
	}, nil
}
