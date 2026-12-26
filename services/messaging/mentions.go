package messaging

import (
	"context"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/groups"
)

var channelMention = regexp.MustCompile(`(^|[^\p{L}\p{N}_])@(?:canal|channel)\b`)

type person struct {
	ID   int64
	Name string
}

func mention(ctx context.Context, actor *models.Actor, conv *models.Conversation, msg *models.Message) ([]models.MessageMention, error) {
	if !strings.Contains(msg.Body, "@") {
		return nil, nil
	}
	var rows []models.MessageMention
	if conv.Kind == models.KindChannel && actor.Can(models.PermPinAndChannelMention) && channelMention.MatchString(msg.Body) {
		rows = append(rows, models.MessageMention{MessageID: msg.ID, Kind: models.MentionChannel})
	}

	mentionedGroups, err := groups.Mentioned(ctx, actor.WorkspaceID, msg.Body)
	if err != nil {
		return nil, err
	}
	for _, g := range mentionedGroups {
		rows = append(rows, models.MessageMention{MessageID: msg.ID, Kind: models.MentionGroup, GroupID: &g.ID})
	}

	people, err := db.Table("workspace_members").Join("users", "users.id", "=", "workspace_members.user_id").
		WhereEq("workspace_members.workspace_id", actor.WorkspaceID).WhereNull("workspace_members.removed_at").
		WhereRaw("users.name <> '' and position('@' || users.name in ?) > 0", msg.Body).
		Select("users.id", "users.name").Get[person](ctx)
	if err != nil {
		return nil, err
	}
	for _, id := range mentionedPeople(msg.Body, people) {
		rows = append(rows, models.MessageMention{MessageID: msg.ID, Kind: models.MentionUser, UserID: &id})
	}
	if len(rows) == 0 {
		return nil, nil
	}

	return rows, model.InsertMany(ctx, rows)
}

// mentionedPeople reads each "@" as the longest name after it, so "@Ana Paula" doesn't call "Ana" too.
func mentionedPeople(body string, people []person) []int64 {
	called := map[string]bool{}
	for i := range len(body) {
		if body[i] != '@' {
			continue
		}
		name := ""
		for _, p := range people {
			rest, ok := strings.CutPrefix(body[i+1:], p.Name)
			next, _ := utf8.DecodeRuneInString(rest)
			if ok && len(p.Name) > len(name) && !unicode.IsLetter(next) && !unicode.IsDigit(next) {
				name = p.Name
			}
		}
		called[name] = true
	}
	var ids []int64
	for _, p := range people {
		if called[p.Name] {
			ids = append(ids, p.ID)
		}
	}

	return ids
}
