package server

/**
 * FILE: static_routes.go
 * PURPOSE: Registers static file and SPA routes.
 */

import (
	"net/http"
	"real-time-forum/internal/http"
)

// registerStaticRoutes serves SPA static files from ./web and index.html.
func registerStaticRoutes(mux *http.ServeMux) {
	// Serve frontend files and support SPA routing.
	spa := handlers.SPAHandler{StaticPath: "./web", IndexPath: "index.html"}
	mux.Handle("/", spa)
}
