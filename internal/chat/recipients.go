// FILE: .\internal\chat\recipients.go
// PURPOSE: Chat: Recipients.

package chat

// RecipientForParticipants returns the other participant ID in a two-user chat.
func RecipientForParticipants(participants map[string]string, senderID string) string {
	for id := range participants {
		if id != senderID {
			return id
		}
	}
	return ""
}

