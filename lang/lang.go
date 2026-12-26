// Package lang translates the server's texts. The code has them in English,
// and each language has a folder of JSON files, one per area.
package lang

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"

	"go.laravel.com/validation"
)

const (
	English    = "en"
	Portuguese = "pt"
	Spanish    = "es"
)

var All = []string{Portuguese, English, Spanish}

//go:embed pt es
var files embed.FS

var catalogs = map[string]map[string]string{Portuguese: load(Portuguese), Spanish: load(Spanish)}

type choice struct{ own, general string }

type contextKey struct{}

// With records the language a person picked, if any, and the platform's.
func With(ctx context.Context, own *string, general string) context.Context {
	c := choice{general: general}
	if own != nil {
		c.own = *own
	}

	return context.WithValue(ctx, contextKey{}, c)
}

// Of is the language to answer in: the person's own, or else the platform's.
func Of(ctx context.Context) string {
	if own := Own(ctx); own != nil {
		return *own
	}

	return General(ctx)
}

// Own is the language the person picked, or nil when they follow the platform's.
func Own(ctx context.Context) *string {
	if c, _ := ctx.Value(contextKey{}).(choice); c.own != "" {
		return &c.own
	}

	return nil
}

// General is the platform's language, for what many people will read.
func General(ctx context.Context) string {
	if c, _ := ctx.Value(contextKey{}).(choice); c.general != "" {
		return c.general
	}

	return Portuguese
}

func T(ctx context.Context, text string, args ...any) string {
	return In(Of(ctx), text, args...)
}

func In(language, text string, args ...any) string {
	if translated, ok := catalogs[language][text]; ok {
		text = translated
	}
	if len(args) == 0 {
		return text
	}

	return fmt.Sprintf(text, args...)
}

// Tag is the language as the browser knows it.
func Tag(language string) string {
	if language == Portuguese {
		return "pt-BR"
	}

	return language
}

// Validation translates the messages of a form's errors, which its rules write without knowing who asks.
func Validation(ctx context.Context, fields validation.Errors) validation.Errors {
	translated := make(validation.Errors, len(fields))
	for i, field := range fields {
		messages := make([]string, len(field.Messages))
		for j, message := range field.Messages {
			messages[j] = T(ctx, message)
			// The framework's own messages carry the field's name in the code, so no catalog has them.
			if messages[j] == message && Of(ctx) != English && strings.HasPrefix(message, "The ") {
				messages[j] = T(ctx, "Check this field.")
			}
		}
		translated[i] = validation.FieldError{Field: field.Field, Messages: messages}
	}

	return translated
}

func load(language string) map[string]string {
	catalog := map[string]string{}
	paths, err := fs.Glob(files, language+"/*.json")
	if err != nil {
		panic(err)
	}
	for _, path := range paths {
		data, err := files.ReadFile(path)
		if err != nil {
			panic(err)
		}
		if err := json.Unmarshal(data, &catalog); err != nil {
			panic(fmt.Errorf("lang: reading %s: %w", path, err))
		}
	}

	return catalog
}
