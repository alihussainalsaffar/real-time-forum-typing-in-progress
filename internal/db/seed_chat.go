package db

// SeedChatData inserts a starter chat and messages when no chats exist.
func SeedChatData() {
	if hasChatSeedData() {
		return
	}
	userIDs := fetchSeedUserIDs()
	if len(userIDs) < 2 {
		return
	}
	insertChatSeed(userIDs)
}
