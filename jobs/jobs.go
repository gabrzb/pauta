package jobs

import "app/services/files"

var All = []any{
	DirectMessage{},
	files.DeleteAttachments{},
	files.PurgeStaleUploads{},
	files.ResizeAvatar{},
}
