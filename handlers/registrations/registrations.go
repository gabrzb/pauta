package registrations

import (
	"errors"
	"strings"

	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/security"
	"app/services/identity"
	"app/services/workspaces"
)

type SignUp struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	// Invite is the code of the invite that led here, accepted once the e-mail is confirmed.
	Invite string `json:"invite"`
}

func (f *SignUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required.Message("Informe nome e sobrenome."), rule.Max(255)),
		rule.Field(&f.Email,
			rule.Required.Message("Digite um e-mail válido."),
			rule.Email.Message("Digite um e-mail válido."),
			rule.Max(255)),
		rule.Field(&f.Invite, rule.Max(20)),
		rule.Field(&f.Password,
			rule.Required.Message("Use pelo menos 8 caracteres."),
			rule.Min(8).Message("Use pelo menos 8 caracteres."),
			hash.Password),
	)
}

// Create shows the sign-up form; arriving from an invite, it names the
// workspace and fills in the invited e-mail.
func Create(r *web.Request) *web.Response {
	code := r.URL.Query().Get("invite")
	if code == "" {
		return inertia.Render("Auth/Signup", inertia.Props{"invite": nil})
	}
	preview, err := workspaces.Find(r, code, nil)
	if errors.Is(err, workspaces.ErrInvalidInvite) {
		return inertia.Render("Auth/Signup", inertia.Props{"invite": nil})
	}
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Auth/Signup", inertia.Props{"invite": inertia.Props{
		"code": code, "workspace": preview.Workspace.Name, "inviter": preview.Inviter, "email": preview.Email,
	}})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}
	if len(strings.Fields(form.Name)) < 2 {
		return web.Invalid("name", "Informe nome e sobrenome.")
	}

	user, err := identity.Register(r, strings.Join(strings.Fields(form.Name), " "), form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	pending := security.Pending{Email: form.Email, Purpose: identity.EmailCode, Invite: form.Invite}
	if user != nil {
		pending.UserID = user.ID
	}
	security.StartPending(r, pending)

	return web.Redirect("/verify")
}
