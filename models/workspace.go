package models

import (
	"strings"
	"time"

	"go.laravel.com/db"
)

type Workspace struct {
	ID          int64      `json:"-"`
	Slug        string     `json:"id"`
	Name        string     `json:"name"`
	Domain      string     `json:"domain" db:",default"`
	CreatedBy   int64      `json:"-"`
	SuspendedAt *time.Time `json:"-"`
	CreatedAt   time.Time  `json:"-"`
	UpdatedAt   time.Time  `json:"-"`
}

func OpenWorkspaces() *db.Query {
	return db.Table("workspaces").Select("id").WhereNull("suspended_at")
}

func EnterableWorkspaces(userID int64) *db.Query {
	return db.Table("workspace_members").Select("workspace_id").WhereEq("user_id", userID).WhereNull("removed_at").
		WhereEq("access_state", AccessActive).WhereIn("workspace_id", OpenWorkspaces())
}

func (w Workspace) Initials() string {
	return Initials(w.Name)
}

func Initials(name string) string {
	var initials []rune
	for _, word := range strings.Fields(name) {
		initials = append(initials, []rune(strings.ToUpper(word))[0])
		if len(initials) == 2 {
			break
		}
	}

	return string(initials)
}
