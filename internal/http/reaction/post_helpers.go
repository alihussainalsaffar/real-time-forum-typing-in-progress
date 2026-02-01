package reaction

/**
 * FILE: post_helpers.go
 * PURPOSE: Database helpers for post reactions.
 */

import (
	"database/sql"
	"real-time-forum/internal/db"
)

// upsertPostReaction upserts a post reaction and returns resulting reaction state.
func upsertPostReaction(postID, userID string, reaction int) (int, error) {
	tx, err := db.DB.Begin()
	if err != nil {
		return 0, err
	}

	var existing int
	err = tx.QueryRow("SELECT reaction FROM post_reactions WHERE post_id = ? AND user_id = ?", postID, userID).Scan(&existing)
	if err != nil && err != sql.ErrNoRows {
		tx.Rollback()
		return 0, err
	}

	newReaction := reaction
	if err == sql.ErrNoRows {
		_, err = tx.Exec(
			"INSERT INTO post_reactions (post_id, user_id, reaction, created_at) VALUES (?, ?, ?, CURRENT_TIMESTAMP)",
			postID, userID, reaction,
		)
	} else {
		if existing == reaction {
			_, err = tx.Exec("DELETE FROM post_reactions WHERE post_id = ? AND user_id = ?", postID, userID)
			newReaction = 0
		} else {
			_, err = tx.Exec(
				"UPDATE post_reactions SET reaction = ?, created_at = CURRENT_TIMESTAMP WHERE post_id = ? AND user_id = ?",
				reaction, postID, userID,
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

// getPostReactionCounts aggregates like/dislike counts for a post.
func getPostReactionCounts(postID string) (int, int, error) {
	var likes, dislikes int
	err := db.DB.QueryRow(`
		SELECT
			COALESCE(SUM(CASE WHEN reaction = 1 THEN 1 ELSE 0 END), 0) AS likes,
			COALESCE(SUM(CASE WHEN reaction = -1 THEN 1 ELSE 0 END), 0) AS dislikes
		FROM post_reactions
		WHERE post_id = ?
	`, postID).Scan(&likes, &dislikes)
	return likes, dislikes, err
}
