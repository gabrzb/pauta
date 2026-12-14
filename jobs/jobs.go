package jobs

import "app/services/files"

var All = []any{
	DirectMessages{},
	files.DeleteAttachments{},
	files.PurgeStaleUploads{},
	files.ResizeAvatar{},
}
