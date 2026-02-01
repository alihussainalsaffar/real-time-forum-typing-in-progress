package server

/**
 * FILE: auth_routes.go
 * PURPOSE: Registers authentication routes.
 */

import (
	"net/http"

	"real-time-forum/internal/auth"
	httpauth "real-time-forum/internal/http/auth"
	"real-time-forum/internal/ws"
)

// registerAuthRoutes registers /api/register, /api/login, /api/logout, /api/me routes.
func registerAuthRoutes(mux *http.ServeMux, hub *ws.Hub) {
	mux.HandleFunc("/api/register", httpauth.RegisterHandler)
	mux.Handle("/api/login", httpauth.LoginHandler(hub))
	mux.Handle("/api/logout", httpauth.LogoutHandler(hub))
	mux.Handle("/api/me", auth.AuthMiddleware(http.HandlerFunc(httpauth.MeHandler)))
}
