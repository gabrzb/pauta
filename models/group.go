package models

import "time"

// GroupProfiles are the roles a group may give its people, narrowest first.
var GroupProfiles = []Role{RoleMessagesOnly, RoleMember, RoleAdmin}

type Group struct {
	ID          int64     `json:"id"`
	WorkspaceID int64     `json:"-"`
	Name        string    `json:"name"`
	Handle      string    `json:"handle"`
	Profile     Role      `json:"profile"`
	Unit        string    `json:"unit" db:",default"`
	OwnerID     *int64    `json:"ownerId"`
	Description string    `json:"description" db:",default"`
	Color       string    `json:"color"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"-"`
}
