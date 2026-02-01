package server

/**
 * FILE: ws_routes.go
 * PURPOSE: Registers WebSocket routes.
 */

import (
	"net/http"
	"real-time-forum/internal/ws"
)

// registerWebsocketRoutes registers /api/ws WebSocket upgrade endpoint.
func registerWebsocketRoutes(mux *http.ServeMux, hub *ws.Hub) {
	mux.HandleFunc("/api/ws", func(w http.ResponseWriter, r *http.Request) {
		ws.ServeWsHub(hub, w, r)
	})
}
