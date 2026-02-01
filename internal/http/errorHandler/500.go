package errorHandler

/**
 * FILE: 500.go
 * PURPOSE: Serves a custom 500 Internal Server Error page.
 */

import "net/http"

const error500Message = "The application shell (index.html) is missing. We cannot load the application."

// ServeError500 serves a custom 500 Internal Server Error page.
// ServeError500 writes the HTML 500 page response when the app shell is missing.
func ServeError500(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusInternalServerError)
	w.Write([]byte(buildErrorPage(http.StatusInternalServerError, "Internal Server Error", error500Message)))
}
