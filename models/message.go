package models

import "time"

type Message struct {
	ID             int64  `json:"id"`
	ConversationID int64  `json:"conversation_id"`
	UserID         int64  `json:"user_id"`
	ParentID       *int64 `json:"parent_id"`
	// ReplyToID quotes another message of the conversation, outside any thread.
	ReplyToID *int64     `json:"reply_to_id"`
	Body      string     `json:"body"`
	EditedAt  *time.Time `json:"edited_at"`
	DeletedAt *time.Time `json:"deleted_at"`
	PinnedAt  *time.Time `json:"pinned_at"`
	PinnedBy  *int64     `json:"pinned_by"`
	ClientID  *string    `json:"client_id"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}
