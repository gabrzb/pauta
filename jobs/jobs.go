package jobs

import (
	"app/services/files"
	"app/services/notifications"
)

var All = []any{
	DirectMessage{},
	files.DeleteAttachments{},
	files.DeleteUpload{},
	files.PurgeStaleUploads{},
	files.ResizeAvatar{},
	notifications.SendDigests{},
}
