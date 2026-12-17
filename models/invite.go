package models

import "time"

// Invite lets someone join a workspace. One with an e-mail serves only that
// e-mail, once; one without is the workspace's link, open until it expires.
type Invite struct {
	ID          int64   `json:"id"`
	WorkspaceID int64   `json:"workspace_id"`
	Email       *string `json:"email"`
	Code        string  `json:"code"`
	// Role is what the invite makes of whoever accepts it: admin, or nil to go by their e-mail's domain.
	Role       *Role      `json:"role"`
	InvitedBy  int64      `json:"invited_by"`
	ExpiresAt  time.Time  `json:"expires_at"`
	AcceptedAt *time.Time `json:"accepted_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}
