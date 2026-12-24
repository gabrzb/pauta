package search

import (
	"go.laravel.com/web"

	"app/models"
	"app/security"
	"app/services/search"
)

type Params struct {
	Q     string `json:"q"`
	From  int64  `json:"de"`
	In    int64  `json:"em"`
	Since string `json:"data"`
	Type  string `json:"tipo"`
}

var (
	dates = map[string]bool{"": true, "hoje": true, "7d": true, "30d": true}
	types = map[string]bool{"": true, "mensagens": true, "arquivos": true, "canais": true, "pessoas": true}
)

func Index(r *web.Request) *web.Response {
	var p Params
	if err := r.QueryInto(&p); err != nil {
		return web.Fail(err)
	}
	if !dates[p.Since] {
		p.Since = ""
	}
	if !types[p.Type] {
		p.Type = ""
	}
	if runes := []rune(p.Q); len(runes) > 200 {
		p.Q = string(runes[:200])
	}
	res, err := search.Search(r, security.CurrentActor(r), search.Filters{
		Q: p.Q, From: p.From, In: p.In, Since: p.Since, Type: p.Type, Zone: models.CurrentUser(r).Prefs().Location(),
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(res)
}
