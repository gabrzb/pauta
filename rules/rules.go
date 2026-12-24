package rules

import (
	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

func Email(email *string) rule.FieldRules {
	return emailOr(email, "Digite um e-mail válido.", "Digite um e-mail válido.")
}

func AdminEmail(email *string) rule.FieldRules {
	return emailOr(email, "Informe o e-mail do administrador.", "E-mail inválido.")
}

func NewPassword(password *string, more ...validation.Rule) rule.FieldRules {
	const short = "Use pelo menos 8 caracteres."

	return rule.Field(password, append([]validation.Rule{rule.Required.Message(short), rule.Min(8).Message(short), hash.Password}, more...)...)
}

func NewPasswordTwice(password *string) rule.FieldRules {
	return NewPassword(password, rule.Confirmed.Message("As senhas não conferem."))
}

func emailOr(email *string, missing, invalid string) rule.FieldRules {
	return rule.Field(email, rule.Required.Message(missing), rule.Email.Message(invalid), rule.Max(255))
}
