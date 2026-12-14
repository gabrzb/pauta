package models

import (
	"strings"
	"time"
)

type Workspace struct {
	ID        int64     `json:"-"`
	Slug      string    `json:"id"`
	Name      string    `json:"name"`
	Domain    string    `json:"domain" db:",default"`
	CreatedBy int64     `json:"-"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
}

// Initials is the workspace's badge on the rail: "Atlas Logística" is "AL".
func (w Workspace) Initials() string {
	return Initials(w.Name)
}

// Initials stands for a name in a badge or avatar: "Atlas Logística" is "AL".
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
