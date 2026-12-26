package security

import (
	"net/http"
	"strings"

	"go.laravel.com/web"
)

var renamedParams = map[string]string{"painel": "panel", "desde": "from", "tipo": "type", "etapa": "step", "editar": "edit"}

var renamedValues = map[string]map[string]string{
	"panel":  {"perfil": "profile", "detalhes": "details", "fixadas": "pinned"},
	"type":   {"mencao": "mention", "resposta": "reply"},
	"step":   {"servidor": "server", "aparencia": "appearance"},
	"status": {"ativos": "active", "suspensos": "suspended", "sem-admin": "no-admin", "convite": "invited"},
}

// OldLinks keeps links from before their parameters had English names working.
type OldLinks struct{}

func (OldLinks) Handle(r *web.Request, next web.Next) *web.Response {
	query, renamed := r.URL.Query(), false
	for old, name := range renamedParams {
		if !query.Has(old) {
			continue
		}
		if !query.Has(name) {
			query[name] = query[old]
		}
		query.Del(old)
		renamed = true
	}
	for name, values := range renamedValues {
		kind, id, hasID := strings.Cut(query.Get(name), ":")
		value, old := values[kind]
		if !old {
			continue
		}
		if hasID {
			value += ":" + id
		}
		query.Set(name, value)
		renamed = true
	}
	if !renamed || r.Method != http.MethodGet {
		return next(r)
	}
	target := *r.URL
	target.RawQuery = query.Encode()

	return web.Redirect(target.RequestURI())
}
