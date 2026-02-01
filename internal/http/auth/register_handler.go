package auth

import (
	"encoding/json"
	"net/http"

	"real-time-forum/internal/auth"
)

// RegisterHandler handles POST /api/register: validates input, creates user, starts session, returns JSON.
func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}
	if msg := validateRegisterRequest(&req); msg != "" {
		http.Error(w, msg, http.StatusBadRequest)
		return
	}

	user, err := buildUserFromRequest(req)
	if err != nil {
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	if err := insertUser(user); err != nil {
		http.Error(w, "User already exists or database error", http.StatusConflict)
		return
	}

	session, err := auth.CreateSession(user.ID)
	if err != nil {
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"message": "User registered successfully, please login"})
		return
	}

	writeSessionCookie(w, session)
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "User registered and logged in successfully",
		"token":   session.Token,
	})
}


