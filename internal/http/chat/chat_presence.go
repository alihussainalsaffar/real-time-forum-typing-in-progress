package chat

import "real-time-forum/internal/models"

// applyPresenceSummaries merges hub presence state into chat summaries.
func applyPresenceSummaries(h *Handler, chats []models.ChatSummary) {
	if h == nil || h.Hub == nil {
		return
	}
	presence := h.Hub.PresenceSnapshot()
	for i := range chats {
		if p, ok := presence[chats[i].ParticipantID]; ok {
			chats[i].Online = p.Online
			if !p.LastSeen.IsZero() {
				ts := p.LastSeen
				chats[i].LastSeen = &ts
			}
		}
	}
}
