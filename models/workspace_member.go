package models

import (
	"time"

	"go.laravel.com/model"
)

// Role is a member's role in a workspace, from the broadest to the narrowest.
type Role string

const (
	RoleOwner        Role = "owner"
	RoleAdmin        Role = "admin"
	RoleMember       Role = "member"
	RoleGuest        Role = "guest"
	RoleMessagesOnly Role = "messages_only"
)

var roleRank = map[Role]int{RoleOwner: 5, RoleAdmin: 4, RoleMember: 3, RoleGuest: 2, RoleMessagesOnly: 1}

// Broader reports whether r reaches further than other: owner > admin >
// member > guest > messages_only.
func (r Role) Broader(other Role) bool {
	return roleRank[r] > roleRank[other]
}

var roleLabels = map[Role]string{
	RoleOwner: "Proprietária", RoleAdmin: "Administrador", RoleMember: "Membro", RoleGuest: "Convidado", RoleMessagesOnly: "Só mensagens",
}

// Label is the role's name on screen.
func (r Role) Label() string {
	return roleLabels[r]
}

// Administers reports whether r runs the workspace: owner and admin.
func (r Role) Administers() bool {
	return r == RoleOwner || r == RoleAdmin
}

// AccessState is whether a member may get in. An employee waits until they
// redeem the code e-mailed to them; "expirado" is never stored, it is a
// waiting member whose last code ran out.
type AccessState string

const (
	AccessActive  AccessState = "ativo"
	AccessWaiting AccessState = "aguardando"
	AccessExpired AccessState = "expirado"
	AccessBlocked AccessState = "bloqueado"
)

type WorkspaceMember struct {
	ID          int64      `json:"id"`
	WorkspaceID int64      `json:"workspace_id"`
	UserID      int64      `json:"user_id"`
	Role        Role       `json:"role"`
	Title       string     `json:"title" db:",default"`
	Status      string     `json:"status" db:",default"`
	LastSeenAt  *time.Time `json:"last_seen_at"`
	RemovedAt   *time.Time `json:"-"`
	// EmployeeNumber (matrícula) and BlockedAt are an employee's (Só mensagens).
	EmployeeNumber *string     `json:"employee_number"`
	AccessState    AccessState `json:"access_state" db:",default"`
	BlockedAt      *time.Time  `json:"blocked_at"`
	CreatedAt      time.Time   `json:"created_at"`
	UpdatedAt      time.Time   `json:"updated_at"`
}

// ActiveMembers queries the memberships an admin hasn't removed. Read
// workspace_members through it: a removed member keeps their row.
func ActiveMembers() *model.Builder[WorkspaceMember] {
	return model.Query[WorkspaceMember]().WhereNull("workspace_members.removed_at")
}

// AdmittedMembers is ActiveMembers who may use the workspace: neither blocked
// nor still waiting to redeem their first access code, in one that isn't suspended.
func AdmittedMembers() *model.Builder[WorkspaceMember] {
	return ActiveMembers().WhereEq("workspace_members.access_state", AccessActive).
		WhereIn("workspace_members.workspace_id", OpenWorkspaces())
}
