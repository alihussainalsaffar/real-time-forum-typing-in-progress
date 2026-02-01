package handlers

/**
 * FILE: static.go
 * PURPOSE: Serves the frontend files (HTML, JS, CSS) to the browser.
 *          Special Logic: Single Page Application (SPA) Support.
 */

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
	"real-time-forum/internal/http/errorHandler"
	"strings"
)

// SPAHandler is a custom file server that handles routing for Single Page Apps.
// If a user visits a URL that doesn't exist on the server (like /login),
// we serve index.html instead of a 404, so the JavaScript Router can handle it.
type SPAHandler struct {
	StaticPath string // The directory where files are (e.g., "./web")
	IndexPath  string // The main landing page (e.g., "index.html")
}

// ServeHTTP serves static files or index.html for SPA routes; returns 404 for missing /api paths.
func (h SPAHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// 1. Clean the URL path to prevent security issues (directory traversal)
	cleanPath := path.Clean(r.URL.Path)
	cleanPath = strings.TrimPrefix(cleanPath, "/")
	fullPath := filepath.Join(h.StaticPath, filepath.FromSlash(cleanPath))

	// 2. Check if the requested file (like /css/style.css) exists on the disk
	info, err := os.Stat(fullPath)
	if os.IsNotExist(err) {
		// Scenario A: Path doesn't exist (e.g., /login or /feed)

		// If the path starts with /api, it's definitely a backend error (actually 404)
		if strings.HasPrefix(r.URL.Path, "/api") {
			http.NotFound(w, r)
			return
		}

		// Otherwise, serve index.html. This is what makes SPA routing work.
		indexPath := filepath.Join(h.StaticPath, h.IndexPath)
		if _, err := os.Stat(indexPath); os.IsNotExist(err) {
			// If even index.html is missing, the project is broken.
			errorHandler.ServeError500(w)
			return
		}

		http.ServeFile(w, r, indexPath)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 3. Scenario B: The path exists but it's a directory (like root "/")
	if info.IsDir() {
		// Just serve index.html
		indexPath := filepath.Join(h.StaticPath, h.IndexPath)
		if _, err := os.Stat(indexPath); os.IsNotExist(err) {
			errorHandler.ServeError500(w)
			return
		}
		http.ServeFile(w, r, indexPath)
		return
	}

	// 4. Scenario C: The file exists and it's a static file (image/css/js)
	// Use Go's built-in file server to send it to the browser.
	http.FileServer(http.Dir(h.StaticPath)).ServeHTTP(w, r)
}
