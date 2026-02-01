# Real-Time Forum

A modern, responsive, and real-time forum application built with Go (backend) and Vanilla JavaScript (frontend).

## Features
- **Real-Time Updates**: Posts and comments appear instantly via WebSockets.
- **Online Users**: Live presence list of currently online users.
- **Authentication**: Secure registration and login with session management.
- **Reactions**: Like/dislike reactions for posts and comments.
- **Comments**: Threaded discussion on each post.
- **Notifications**: Fade-out notifications for incoming chat messages.
- **Dynamic UI**: Single-page application (SPA) architecture with smooth transitions and animated backgrounds.
- **Filtering**: Filter posts by category.
- **Launch Screen**: Professional splash screen transition on load.

## Prerequisites
- **Go**: Version 1.24 or higher.
- **C Compiler**: MinGW-w64 or GCC (required for SQLite support). Ensure `gcc` is in your PATH.

## Installation

1. **Clone or Download** the project files.
2. **Install Dependencies**:
   ```powershell
   go mod download
   ```

## Project Structure
```
.
|-- main.go
|-- internal
|   |-- auth
|   |-- chat
|   |-- db
|   |   |-- migrations
|   |   `-- seed_*.go
|   |-- http
|   |   |-- auth
|   |   |-- chat
|   |   |-- comment
|   |   |-- errorHandler
|   |   |-- post
|   |   |-- reaction
|   |   |-- category.go
|   |   |-- handler.go
|   |   |-- static.go
|   |   `-- user_lookup.go
|   |-- models
|   |-- server
|   `-- ws
|-- web
|   |-- assets
|   |-- src
|   |   |-- css
|   |   |   |-- base
|   |   |   |-- layout
|   |   |   |-- components
|   |   |   |-- auth
|   |   |   |-- post
|   |   |   |-- chat
|   |   |   `-- notifications.css / online.css
|   |   `-- js
|   |       |-- app
|   |       |-- auth
|   |       |-- chat
|   |       |-- forum
|   |       |-- notifications
|   |       |-- online
|   |       |-- router
|   |       |-- store
|   |       |-- utils
|   |       |-- ws
|   |       |-- app.js
|   |       `-- chat.js
|   `-- index.html
|-- run.ps1 / run.sh
|-- stop.ps1 / stop.sh
`-- forum.db
```
## How to Run

### Option 1: Using the Run Script (Windows)
Right-click `run.ps1` and select "Run with PowerShell", or run it from your terminal:
```powershell
./run.ps1
```

### Option 2: Using the Run Script (Linux/macOS)
Give the script execution permissions and run it:
```bash
chmod +x run.sh
./run.sh
```

### Option 3: Manual Run
Set CGO to enabled and run the project using Go:
```powershell
# Windows
$env:CGO_ENABLED = "1"
go run .

# Linux/macOS
export CGO_ENABLED=1
go run .
```

The application will be available at [http://localhost:8080](http://localhost:8080).

## Technical Stack
- **Backend**: Go with `net/http`, `gorilla/websocket`, and `go-sqlite3`.
- **Frontend**: Vanilla HTML5, CSS3 (Gradients, Animations, Glassmorphism), and ES6 JavaScript.
- **Database**: SQLite3.

