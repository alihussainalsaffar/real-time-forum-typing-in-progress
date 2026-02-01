// FILE: .\internal\http\post\list_query.go
// PURPOSE: Post: List Query.

package post

// buildPostsQuery builds SQL and args for listing posts with optional category filter.
func buildPostsQuery(categoryID string, userID string, limit int, offset int) (string, []interface{}) {
	if categoryID != "" {
		query := `
			SELECT p.id, p.user_id, p.title, p.content, p.created_at, u.nickname,
				COALESCE(pr.likes, 0) AS likes,
				COALESCE(pr.dislikes, 0) AS dislikes,
				COALESCE(ur.reaction, 0) AS user_reaction
			FROM posts p
			JOIN users u ON p.user_id = u.id
			LEFT JOIN (
				SELECT post_id,
					SUM(CASE WHEN reaction = 1 THEN 1 ELSE 0 END) AS likes,
					SUM(CASE WHEN reaction = -1 THEN 1 ELSE 0 END) AS dislikes
				FROM post_reactions
				GROUP BY post_id
			) pr ON pr.post_id = p.id
			LEFT JOIN (
				SELECT post_id, reaction FROM post_reactions WHERE user_id = ?
			) ur ON ur.post_id = p.id
			JOIN post_categories pc ON p.id = pc.post_id
			WHERE pc.category_id = ?
			ORDER BY p.created_at DESC
			LIMIT ? OFFSET ?
		`
		args := []interface{}{userID, categoryID, limit, offset}
		return query, args
	}

	query := `
		SELECT p.id, p.user_id, p.title, p.content, p.created_at, u.nickname,
			COALESCE(pr.likes, 0) AS likes,
			COALESCE(pr.dislikes, 0) AS dislikes,
			COALESCE(ur.reaction, 0) AS user_reaction
		FROM posts p
		JOIN users u ON p.user_id = u.id
		LEFT JOIN (
			SELECT post_id,
				SUM(CASE WHEN reaction = 1 THEN 1 ELSE 0 END) AS likes,
				SUM(CASE WHEN reaction = -1 THEN 1 ELSE 0 END) AS dislikes
			FROM post_reactions
			GROUP BY post_id
		) pr ON pr.post_id = p.id
		LEFT JOIN (
			SELECT post_id, reaction FROM post_reactions WHERE user_id = ?
		) ur ON ur.post_id = p.id
		ORDER BY p.created_at DESC
		LIMIT ? OFFSET ?
	`
	args := []interface{}{userID, limit, offset}
	return query, args
}

