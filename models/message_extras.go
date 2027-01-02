package models

import (
	"fmt"
	"time"
)

type MentionKind string

const (
	MentionUser    MentionKind = "user"
	MentionGroup   MentionKind = "group"
	MentionChannel MentionKind = "channel"
)

// MentionsPerson is the SQL condition for a row of message_mentions, called mm, to reach a person: by name, by group or by the whole channel.
func MentionsPerson(userID string) string {
	return fmt.Sprintf(`(mm.user_id = %[1]s or mm.kind = '%[2]s' or mm.group_id in (select group_id from group_members where user_id = %[1]s))`,
		userID, MentionChannel)
}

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
