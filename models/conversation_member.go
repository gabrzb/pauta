package models

import "time"

type ConversationMember struct {
	ID                int64     `json:"id"`
	ConversationID    int64     `json:"conversation_id"`
	UserID            int64     `json:"user_id"`
	LastReadMessageID *int64    `json:"last_read_message_id"`
	Muted             bool      `json:"muted" db:",default"`
	JoinedAt          time.Time `json:"joined_at"`
}
