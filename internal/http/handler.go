package handlers

/**
 * FILE: handler.go
 * PURPOSE: Stores shared handler dependencies for forum routes.
 */

import "real-time-forum/internal/ws"

// WSHandler is a struct that can hold dependencies.
// Here, we hold a pointer to the WebSocket Hub so handlers can broadcast updates.
type WSHandler struct {
	Hub *ws.Hub
}
