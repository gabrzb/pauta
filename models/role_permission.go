package models

// Permission is one of the switches an admin may flip for the member, guest
// and "Só mensagens" roles. Sending messages is always allowed.
type Permission string

const (
	PermAttachments          Permission = "attachments"
	PermReact                Permission = "react"
	PermEditOwn              Permission = "edit_own"
	PermDMAny                Permission = "dm_any"
	PermBrowseChannels       Permission = "browse_channels"
	PermCreateChannels       Permission = "create_channels"
	PermPinAndChannelMention Permission = "pin_and_channel_mention"
	PermDirectory            Permission = "directory"
)

var Permissions = []Permission{
	PermAttachments, PermReact, PermEditOwn, PermDMAny,
	PermBrowseChannels, PermCreateChannels, PermPinAndChannelMention, PermDirectory,
}

// ConfigurableRoles are the roles whose permissions an admin sets; owners and
// admins may do everything.
var ConfigurableRoles = []Role{RoleMessagesOnly, RoleMember, RoleGuest}

type RolePermission struct {
	ID          int64      `json:"id"`
	WorkspaceID int64      `json:"workspace_id"`
	Role        Role       `json:"role"`
	Permission  Permission `json:"permission"`
	Allowed     bool       `json:"allowed"`
}
