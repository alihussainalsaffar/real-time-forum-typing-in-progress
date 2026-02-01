package main

/**
 * PROJECT: Real-Time Forum
 * PURPOSE: This is the entry point of the Go backend server.
 *          It initializes the database, starts the WebSocket hub, and sets up all the API routes.
 *
 * FLOW:
 * 1. Initialize Database (SQLite)
 * 2. Initialize WebSocket Hub (for real-time features like chat and updates)
 * 3. Define API Routes (Auth, Forum, WebSocket, Chat)
 * 4. Serve Static Files (Frontend)
 * 5. Start HTTP Server
 */

import (
	"log"
	"net/http"
	"real-time-forum/internal/db"
	"real-time-forum/internal/http"
	"real-time-forum/internal/http/chat"
	"real-time-forum/internal/server"
	"real-time-forum/internal/ws"
)

func main() {
	// 1. Initialize Database
	// This creates the database file (forum.db) if it doesn't exist,
	// runs migrations (creates tables), and seeds initial data (like categories).
	db.InitDB()

	// 2. Initialize WebSocket Hub
	// The Hub is the "central exchange" for WebSocket messages.
	// It tracks all connected clients and broadcasts messages to them.
	hub := ws.NewHub()
	// We run the hub's Run() method in a separate "goroutine" (thread)
	// so it can listen for messages without blocking the rest of the server.
	go hub.Run()

	// 3. Initialize Forum Handler with Hub
	// Some handlers need access to the Hub (e.g., to notify users when a new post is created).
	forumHandler := &handlers.WSHandler{Hub: hub}
	chatHandler := &chat.Handler{Hub: hub}

	// 4. Register routes
	mux := http.NewServeMux()
	server.RegisterRoutes(mux, hub, forumHandler, chatHandler)

	// 5. Start HTTP Server
	log.Println("Server started on http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
