package db


// hasChatSeedData returns true if any chat rows already exist.
func hasChatSeedData() bool {
	var existing int
	if err := DB.QueryRow("SELECT COUNT(*) FROM chats").Scan(&existing); err != nil {
		return true
	}
	return existing > 0
}

// fetchSeedUserIDs fetches two earliest users to seed a starter chat.
func fetchSeedUserIDs() []string {
	rows, err := DB.Query("SELECT id FROM users ORDER BY created_at ASC LIMIT 2")
	if err != nil {
		return nil
	}
	defer rows.Close()

	userIDs := make([]string, 0, 2)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			continue
		}
		userIDs = append(userIDs, id)
	}
	return userIDs
}



