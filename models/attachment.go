package models

import "time"

// AttachmentStatus is pending from the upload URL until a message takes the file.
type AttachmentStatus string

const (
	AttachmentPending AttachmentStatus = "pending"
	AttachmentReady   AttachmentStatus = "ready"
)

type Attachment struct {
	ID             int64            `json:"id"`
	WorkspaceID    int64            `json:"workspace_id"`
	ConversationID int64            `json:"conversation_id"`
	MessageID      *int64           `json:"message_id"`
	UploaderID     int64            `json:"uploader_id"`
	DiskPath       string           `json:"-"`
	Name           string           `json:"name"`
	Size           int64            `json:"size"`
	Mime           string           `json:"mime"`
	Status         AttachmentStatus `json:"status" db:",default"`
	CreatedAt      time.Time        `json:"created_at"`
	UpdatedAt      time.Time        `json:"updated_at"`
}
