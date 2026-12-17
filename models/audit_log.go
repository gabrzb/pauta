package models

import (
	"time"

	"go.laravel.com/db"
)

// AuditLog records an administrative action: a role change, a removal, a
// block, a code generated, a profile edited, a group deleted.
type AuditLog struct {
	ID int64 `json:"id"`
	// WorkspaceID is nil for an action on the platform itself.
	WorkspaceID *int64                  `json:"workspace_id"`
	ActorID     *int64                  `json:"actor_id"`
	Action      string                  `json:"action"`
	TargetType  string                  `json:"target_type"`
	TargetID    int64                   `json:"target_id"`
	Data        db.JSON[map[string]any] `json:"data"`
	CreatedAt   time.Time               `json:"created_at"`
}

func (AuditLog) TableName() string {
	return "audit_log"
}
