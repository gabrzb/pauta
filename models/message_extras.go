package models

import "time"

// MentionKind is whom a mention reaches: a person, a group or the whole channel.
type MentionKind string

const (
	MentionUser    MentionKind = "user"
	MentionGroup   MentionKind = "group"
	MentionChannel MentionKind = "canal"
)

type MessageMention struct {
	ID        int64       `json:"id"`
	MessageID int64       `json:"message_id"`
	Kind      MentionKind `json:"kind"`
	UserID    *int64      `json:"user_id"`
	GroupID   *int64      `json:"group_id"`
}

type Draft struct {
	ID             int64     `json:"id"`
	UserID         int64     `json:"user_id"`
	ConversationID int64     `json:"conversation_id"`
	ParentID       *int64    `json:"parent_id"`
	Body           string    `json:"body"`
	UpdatedAt      time.Time `json:"updated_at"`
}
