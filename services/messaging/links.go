package messaging

import (
	"context"
	"regexp"
	"strconv"

	"go.laravel.com/db"

	"app/models"
)

// Linked is a message another one links to, as its card shows it.
type Linked struct {
	ID string `json:"id"`
	// Channel is empty when the message is in a DM.
	Channel string `json:"channel"`
	Text    string `json:"text"`
}

// messageLink is what "Copiar link" writes, after the site's address.
var messageLink = regexp.MustCompile(`/w/[a-z0-9-]+/c/\d+\S*#m-(\d{1,18})\b`)

// addLinks gives each item the messages its text links to, among those in the
// conversations userID is in.
func addLinks(ctx context.Context, userID int64, items []Item) error {
	var ids []int64
	links := make([][]int64, len(items))
	for i, item := range items {
		for _, match := range messageLink.FindAllStringSubmatch(item.Text, -1) {
			id, _ := strconv.ParseInt(match[1], 10, 64)
			links[i] = append(links[i], id)
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := db.Table("messages as m").Join("conversations as c", "c.id", "=", "m.conversation_id").
		WhereIn("m.id", ids).WhereNull("m.deleted_at").
		WhereIn("c.workspace_id", models.EnterableWorkspaces(userID)).
		WhereIn("m.conversation_id", db.Table("conversation_members").Select("conversation_id").WhereEq("user_id", userID)).
		SelectRaw("m.id, c.name as channel, left(m.body, 200) as body").
		Get[struct {
		ID      int64
		Channel *string
		Body    string
	}](ctx)
	if err != nil {
		return err
	}
	for i := range items {
		for _, id := range links[i] {
			for _, r := range rows {
				if r.ID != id {
					continue
				}
				l := Linked{ID: strconv.FormatInt(id, 10), Text: r.Body}
				if r.Channel != nil {
					l.Channel = *r.Channel
				}
				items[i].Links = append(items[i].Links, l)
			}
		}
	}

	return nil
}
