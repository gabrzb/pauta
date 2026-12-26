package models

import "time"

type ConversationKind string

const (
	KindChannel ConversationKind = "channel"
	KindDM      ConversationKind = "dm"
	KindGroupDM ConversationKind = "group"
)

type Conversation struct {
	ID          int64            `json:"id"`
	WorkspaceID int64            `json:"workspace_id"`
	Kind        ConversationKind `json:"kind"`
	Name        *string          `json:"name"`
	Topic       string           `json:"topic" db:",default"`
	Description string           `json:"description" db:",default"`
	Private     bool             `json:"private" db:",default"`
	ArchivedAt  *time.Time       `json:"archived_at"`
	CreatedBy   int64            `json:"created_by"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
}
