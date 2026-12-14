package jobs

import "app/services/files"

var All = []any{
	files.DeleteAttachments{},
	files.PurgeStaleUploads{},
	files.ResizeAvatar{},
}
