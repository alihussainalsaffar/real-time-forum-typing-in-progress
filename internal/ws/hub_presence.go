package ws

import "time"

// markOnline marks a user online and updates last_seen.
func (h *Hub) markOnline(userID string) {
	h.presence[userID] = Presence{Online: true, LastSeen: time.Now()}
}

// markOffline marks a user offline and updates last_seen.
func (h *Hub) markOffline(userID string) {
	h.presence[userID] = Presence{Online: false, LastSeen: time.Now()}
}

// MarkHeartbeat refreshes last_seen for an online user.
func (h *Hub) MarkHeartbeat(userID string) {
	if p, ok := h.presence[userID]; ok {
		p.LastSeen = time.Now()
		p.Online = true
		h.presence[userID] = p
	}
}

// PresenceSnapshot returns a copy of current presence state.
func (h *Hub) PresenceSnapshot() map[string]Presence {
	out := make(map[string]Presence, len(h.presence))
	for k, v := range h.presence {
		out[k] = v
	}
	return out
}
