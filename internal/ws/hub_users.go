package ws

// OnlineUser is a minimal online user representation for UI lists.
type OnlineUser struct {
	ID       string `json:"id"`
	Nickname string `json:"nickname"`
}

// OnlineUsers returns the list of currently connected users with nicknames.
func (h *Hub) OnlineUsers() []OnlineUser {
	users := make([]OnlineUser, 0, len(h.clientsByUser))
	for userID, clients := range h.clientsByUser {
		nickname := ""
		for c := range clients {
			if c != nil && c.user != nil {
				nickname = c.user.Nickname
				break
			}
		}
		users = append(users, OnlineUser{ID: userID, Nickname: nickname})
	}
	return users
}
