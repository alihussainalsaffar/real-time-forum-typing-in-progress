package chat

import "real-time-forum/internal/ws"

// Handler holds dependencies for chat HTTP handlers.
type Handler struct {
	Hub *ws.Hub
}
