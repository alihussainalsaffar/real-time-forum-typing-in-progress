package errorHandler

/**
 * FILE: 404.go
 * PURPOSE: Serves a 404 page using the same layout as the 500 page.
 */

import "net/http"

// ServeError404 serves a 404 Not Found error page.
// ServeError404 writes the HTML 404 page response.
func ServeError404(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	w.Write([]byte(buildErrorPage(http.StatusNotFound, "Not Found", "The page you are looking for doesn't exist.")))
}
