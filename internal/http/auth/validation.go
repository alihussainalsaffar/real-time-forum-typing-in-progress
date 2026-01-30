package auth

import (
	"regexp"
	"strings"
)

const (
	minNicknameLen = 3
	maxNicknameLen = 20
	minPasswordLen = 6
	maxPasswordLen = 72
	minAge         = 12
	maxAge         = 100
	maxNameLen     = 50
	maxEmailLen    = 254
)

var (
	nicknameRegex = regexp.MustCompile(`^[A-Za-z0-9_]+$`)
	nameRegex     = regexp.MustCompile(`^[A-Za-z][A-Za-z '\\-]*$`)
	emailRegex    = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
)

func validateLoginRequest(req *LoginRequest) string {
	req.Identifier = strings.TrimSpace(req.Identifier)

	if req.Identifier == "" {
		return "Identifier is required."
	}

	if strings.Contains(req.Identifier, "@") {
		if len(req.Identifier) > maxEmailLen || !emailRegex.MatchString(req.Identifier) {
			return "Email format is invalid."
		}
	} else {
		if len(req.Identifier) < minNicknameLen || len(req.Identifier) > maxNicknameLen || !nicknameRegex.MatchString(req.Identifier) {
			return "Nickname must be 3-20 characters and contain only letters, numbers, or underscores."
		}
	}

	if req.Password == "" {
		return "Password is required."
	}
	if len(req.Password) < minPasswordLen || len(req.Password) > maxPasswordLen {
		return "Password must be 6-72 characters."
	}

	return ""
}

func validateRegisterRequest(req *RegisterRequest) string {
	req.Nickname = strings.TrimSpace(req.Nickname)
	req.Gender = strings.TrimSpace(req.Gender)
	req.FirstName = strings.TrimSpace(req.FirstName)
	req.LastName = strings.TrimSpace(req.LastName)
	req.Email = strings.TrimSpace(req.Email)

	if req.Nickname == "" {
		return "Nickname is required."
	}
	if len(req.Nickname) < minNicknameLen || len(req.Nickname) > maxNicknameLen || !nicknameRegex.MatchString(req.Nickname) {
		return "Nickname must be 3-20 characters and contain only letters, numbers, or underscores."
	}

	if req.Age < minAge || req.Age > maxAge {
		return "Age must be between 12 and 100."
	}

	if req.Gender == "" {
		return "Gender is required."
	}
	if strings.EqualFold(req.Gender, "male") {
		req.Gender = "Male"
	} else if strings.EqualFold(req.Gender, "female") {
		req.Gender = "Female"
	} else {
		return "Gender must be Male or Female."
	}

	if req.FirstName == "" {
		return "First name is required."
	}
	if len(req.FirstName) > maxNameLen || !nameRegex.MatchString(req.FirstName) {
		return "First name can only contain letters, spaces, apostrophes, or hyphens."
	}

	if req.LastName == "" {
		return "Last name is required."
	}
	if len(req.LastName) > maxNameLen || !nameRegex.MatchString(req.LastName) {
		return "Last name can only contain letters, spaces, apostrophes, or hyphens."
	}

	if req.Email == "" {
		return "Email is required."
	}
	if len(req.Email) > maxEmailLen || !emailRegex.MatchString(req.Email) {
		return "Email format is invalid."
	}

	if req.Password == "" {
		return "Password is required."
	}
	if len(req.Password) < minPasswordLen || len(req.Password) > maxPasswordLen {
		return "Password must be 6-72 characters."
	}

	return ""
}
