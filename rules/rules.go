package rules

import (
	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// TooManyTries is shown beside the field, with the seconds left.
const TooManyTries = "Too many tries. Try again in :seconds s."

func FullName(name *string) rule.FieldRules {
	const missing = "Enter your first and last name."

	return rule.Field(name, rule.Required.Message(missing), rule.Regex(`\S\s+\S`).Message(missing), rule.Max(255))
}

func MessageBody(body *string, more ...validation.Rule) rule.FieldRules {
	return rule.Field(body, append(more, rule.Max(4000))...)
}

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
