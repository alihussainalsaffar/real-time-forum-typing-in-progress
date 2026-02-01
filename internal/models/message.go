package models

import "time"

type ChatSummary struct {
	ID                  string     `json:"id"`
	ParticipantID       string     `json:"participant_id"`
	ParticipantNickname string     `json:"participant_nickname"`
	LastMessage         string     `json:"last_message"`
	LastMessageAt       *time.Time `json:"last_message_at"`
	LastMessageSenderID string     `json:"last_message_sender_id"`
	UnreadCount         int        `json:"unread_count"`
	Online              bool       `json:"online"`
	LastSeen            *time.Time `json:"last_seen,omitempty"`
}

type ChatMessage struct {
	ID             string    `json:"id"`
	ChatID         string    `json:"chat_id"`
	SenderID       string    `json:"sender_id"`
	SenderNickname string    `json:"sender_nickname"`
	RecipientID    string    `json:"recipient_id,omitempty"`
	Content        string    `json:"content"`
	CreatedAt      time.Time `json:"created_at"`
	IsRead         bool      `json:"is_read"`
}
