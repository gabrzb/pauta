package models

// Actor is a member acting in a workspace: their effective role and, for the
// roles an admin configures, the permissions the workspace gives that role.
type Actor struct {
	UserID      int64
	WorkspaceID int64
	Role        Role
	Perms       map[Permission]bool
}

// Can reports whether the actor has perm. Owners and admins have them all.
func (a *Actor) Can(perm Permission) bool {
	return a.Role.Administers() || a.Perms[perm]
}
