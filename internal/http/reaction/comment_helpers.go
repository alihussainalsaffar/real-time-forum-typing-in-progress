package reaction

/**
 * FILE: comment_helpers.go
 * PURPOSE: Database helpers for comment reactions.
 */

import (
	"database/sql"
	"real-time-forum/internal/db"
)

// upsertCommentReaction upserts a comment reaction and returns resulting reaction state.
func upsertCommentReaction(commentID, userID string, reaction int) (int, error) {
	tx, err := db.DB.Begin()
	if err != nil {
		return 0, err
	}

	var existing int
	err = tx.QueryRow("SELECT reaction FROM comment_reactions WHERE comment_id = ? AND user_id = ?", commentID, userID).Scan(&existing)
	if err != nil && err != sql.ErrNoRows {
		tx.Rollback()
		return 0, err
	}

	newReaction := reaction
	if err == sql.ErrNoRows {
		_, err = tx.Exec(
			"INSERT INTO comment_reactions (comment_id, user_id, reaction, created_at) VALUES (?, ?, ?, CURRENT_TIMESTAMP)",
			commentID, userID, reaction,
		)
	} else {
		if existing == reaction {
			_, err = tx.Exec("DELETE FROM comment_reactions WHERE comment_id = ? AND user_id = ?", commentID, userID)
			newReaction = 0
		} else {
			_, err = tx.Exec(
				"UPDATE comment_reactions SET reaction = ?, created_at = CURRENT_TIMESTAMP WHERE comment_id = ? AND user_id = ?",
				reaction, commentID, userID,
			)
		}
	}

	if err != nil {
		tx.Rollback()
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return newReaction, nil
}

// getCommentReactionCounts aggregates like/dislike counts for a comment.
func getCommentReactionCounts(commentID string) (int, int, error) {
	var likes, dislikes int
	err := db.DB.QueryRow(`
		SELECT
			COALESCE(SUM(CASE WHEN reaction = 1 THEN 1 ELSE 0 END), 0) AS likes,
			COALESCE(SUM(CASE WHEN reaction = -1 THEN 1 ELSE 0 END), 0) AS dislikes
		FROM comment_reactions
		WHERE comment_id = ?
	`, commentID).Scan(&likes, &dislikes)
	return likes, dislikes, err
}
