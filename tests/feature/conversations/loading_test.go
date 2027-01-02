package conversations_test

import (
	"context"
	"strings"
	"sync"
	"testing"

	"go.laravel.com/db"

	"app/bootstrap"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAPartialReloadReadsOnlyWhatItAsksFor(t *testing.T) {
	var mu sync.Mutex
	var ran []string
	options := bootstrap.Options()
	options.QueryListener = func(_ context.Context, q db.ExecutedQuery) {
		mu.Lock()
		defer mu.Unlock()
		ran = append(ran, q.SQL)
	}
	client := tests.NewApp(t, options)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	carla, _ := tests.Member(t, client, ws, models.RoleMember)
	product := tests.Channel(t, client, ws, "produto", false, &owner, &carla)
	tests.Message(t, client, product, &owner, nil)
	page := client.ActingAs(&carla).Get(path(product, "")).AssertOK()

	reads := func(table string, props ...string) bool {
		ran = nil
		page.ReloadOnly(props...).AssertOK()
		for _, sql := range ran {
			if strings.Contains(sql, table) {
				return true
			}
		}

		return false
	}
	for _, c := range []struct {
		prop, table string
		want        bool
	}{
		{"messages", "reactions", true},
		{"messages", `"pinned_at" is not null`, false},
		{"messages", "message_mentions", false},
		{"pinned", `"pinned_at" is not null`, true},
		{"drafts", "drafts", true},
		{"drafts", "reactions", false},
		{"drafts", `"pinned_at" is not null`, false},
		{"conversations", `order by "users"."name"`, false},
		{"members", `order by "users"."name"`, true},
	} {
		if got := reads(c.table, c.prop); got != c.want {
			t.Errorf("reloading %s reads %s = %v, want %v", c.prop, c.table, got, c.want)
		}
	}
}

func TestTheSidebarCountsTheMembersOfAChannel(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	ws := tests.Workspace(t, client, &owner, "Atlas")
	carla, _ := tests.Member(t, client, ws, models.RoleMember)
	left, member := tests.Member(t, client, ws, models.RoleMember)
	product := tests.Channel(t, client, ws, "produto", false, &owner, &carla, &left)
	client.ActingAs(&owner).Delete("/w/atlas/admin/members/" + models.IDString(member.ID)).AssertOK()
	client.ActingAs(&owner).PostJSON("/w/atlas/dms", map[string]any{"user_ids": []int64{carla.ID}}).AssertOK()

	ids := []string{models.IDString(owner.ID), models.IDString(carla.ID)}
	client.ActingAs(&carla).Get(path(product, "")).
		AssertProp("conversations.0.memberCount", 2).AssertProp("conversations.0.members", []string{}).
		AssertProp("conversations.1.members", []string{ids[1], ids[0]}).
		AssertProp("conversation.memberCount", 2).AssertProp("conversation.members", ids)
}
