// Package auditlogs is the superadmin's "Histórico" page.
package auditlogs

import (
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services/platform"
)

// Query is the page's address: Since and Until are days, as in 2026-12-31,
// both included.
type Query struct {
	Q         string `json:"q"`
	Workspace int64  `json:"workspace"`
	Action    string `json:"action"`
	Since     string `json:"since"`
	Until     string `json:"until"`
}

type workspace struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func Index(r *web.Request) *web.Response {
	query, filters, err := Filters(r)
	if err != nil {
		return web.Fail(err)
	}
	lines, err := platform.History(r, models.CurrentUser(r), filters, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	all, err := db.Table("workspaces").Select("id", "name").OrderBy("name").OrderBy("id").Get[workspace](r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Superadmin/History", inertia.Props{
		"lines": lines.WithQueryString(), "filters": query, "workspaces": all, "actions": platform.ActionTypes,
	})
}

// Filters reads the address. A filter it doesn't know is dropped, never
// passed on to the query.
func Filters(r *web.Request) (Query, platform.HistoryFilters, error) {
	var query Query
	if err := r.QueryInto(&query); err != nil {
		return query, platform.HistoryFilters{}, err
	}
	if !slices.ContainsFunc(platform.ActionTypes, func(t platform.ActionType) bool { return t.Value == query.Action }) {
		query.Action = ""
	}
	loc := models.CurrentUser(r).Prefs().Location()
	since, err := time.ParseInLocation(time.DateOnly, query.Since, loc)
	if err != nil {
		query.Since = ""
	}
	until, err := time.ParseInLocation(time.DateOnly, query.Until, loc)
	if err != nil {
		query.Until = ""
	} else {
		until = until.AddDate(0, 0, 1)
	}

	return query, platform.HistoryFilters{Q: query.Q, Workspace: query.Workspace, Action: query.Action, Since: since, Until: until}, nil
}
