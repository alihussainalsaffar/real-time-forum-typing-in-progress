// FILE: .\internal\chat\time_parse.go
// PURPOSE: Chat: Time Parse.

package chat

import "time"

// ParseDBTimeString parses DB timestamp strings into time.Time.
func ParseDBTimeString(value string) time.Time {
	if value == "" {
		return time.Time{}
	}
	layouts := []string{
		time.RFC3339Nano,
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05-07:00",
		"2006-01-02 15:04:05",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, value); err == nil {
			return t
		}
	}
	return time.Time{}
}

