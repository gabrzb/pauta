package models

type Actor struct {
	UserID      int64
	WorkspaceID int64
	Role        Role
	Perms       map[Permission]bool
}

func (a *Actor) Can(perm Permission) bool {
	return a.Role.Administers() || a.Perms[perm]
}
