package models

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

var ConfigurableRoles = []Role{RoleMessagesOnly, RoleMember, RoleGuest}

type RolePermission struct {
	ID          int64      `json:"id"`
	WorkspaceID int64      `json:"workspace_id"`
	Role        Role       `json:"role"`
	Permission  Permission `json:"permission"`
	Allowed     bool       `json:"allowed"`
}
