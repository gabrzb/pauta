package rules

import (
	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

func Email(email *string) rule.FieldRules {
	return emailOr(email, "Enter a valid e-mail.", "Enter a valid e-mail.")
}

func AdminEmail(email *string) rule.FieldRules {
	return emailOr(email, "Enter the administrator's e-mail.", "Invalid e-mail.")
}

func NewPassword(password *string, more ...validation.Rule) rule.FieldRules {
	const short = "Use at least 8 characters."

	return rule.Field(password, append([]validation.Rule{rule.Required.Message(short), rule.Min(8).Message(short), hash.Password}, more...)...)
}

func NewPasswordTwice(password *string) rule.FieldRules {
	return NewPassword(password, rule.Confirmed.Message("The two passwords are different."))
}

func emailOr(email *string, missing, invalid string) rule.FieldRules {
	return rule.Field(email, rule.Required.Message(missing), rule.Email.Message(invalid), rule.Max(255))
}
