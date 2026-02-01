// FILE: .\internal\http\auth\register_user.go
// PURPOSE: Auth: Register User.

package auth

import (
	"real-time-forum/internal/db"
	"real-time-forum/internal/models"

	"github.com/gofrs/uuid"
	"golang.org/x/crypto/bcrypt"
)

// buildUserFromRequest hashes password and builds a User model from registration input.
func buildUserFromRequest(req RegisterRequest) (models.User, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return models.User{}, err
	}
	userID, err := uuid.NewV4()
	if err != nil {
		return models.User{}, err
	}
	return models.User{
		ID:        userID.String(),
		Nickname:  req.Nickname,
		Age:       req.Age,
		Gender:    req.Gender,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		Password:  string(hashedPassword),
	}, nil
}

// insertUser inserts a new user row into the users table.
func insertUser(user models.User) error {
	query := `INSERT INTO users (id, nickname, age, gender, first_name, last_name, email, password) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	_, err := db.DB.Exec(query, user.ID, user.Nickname, user.Age, user.Gender, user.FirstName, user.LastName, user.Email, user.Password)
	return err
}

