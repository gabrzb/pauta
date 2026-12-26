package lang

import (
	"context"
	"encoding/json"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"testing"

	"go.laravel.com/validation"
)

var blank = regexp.MustCompile(`%[a-z]|:seconds`)

func TestEveryLanguageHasTheSameTexts(t *testing.T) {
	read := func(file string) map[string]string {
		data, err := files.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var texts map[string]string
		if err := json.Unmarshal(data, &texts); err != nil {
			t.Fatal(err)
		}

		return texts
	}
	areas, _ := fs.Glob(files, "*/*.json")
	seen := map[string]string{}
	for _, area := range areas {
		other := map[string]string{Portuguese: Spanish, Spanish: Portuguese}[path.Dir(area)]
		theirs := read(path.Join(other, path.Base(area)))
		for text, translated := range read(area) {
			if _, ok := theirs[text]; !ok {
				t.Errorf("%s has %q, but %s doesn't", area, text, other)
			}
			if !slices.Equal(blank.FindAllString(text, -1), blank.FindAllString(translated, -1)) {
				t.Errorf("%s: %q fills in other blanks than %q", area, translated, text)
			}
			if first, twice := seen[path.Dir(area)+text]; twice {
				t.Errorf("%q is in both %s and %s", text, first, area)
			}
			seen[path.Dir(area)+text] = area
		}
	}
}

func TestAPersonsLanguageComesBeforeThePlatforms(t *testing.T) {
	spanish := Spanish
	for _, c := range []struct {
		own  *string
		want string
	}{{nil, "Home"}, {&spanish, "Inicio"}} {
		if got := T(With(context.Background(), c.own, English), "Home"); got != c.want {
			t.Errorf("got %q, want %q", got, c.want)
		}
	}
}

func TestTheFrameworksMessagesDontShowUpInEnglish(t *testing.T) {
	fields := validation.Errors{{Field: "name", Messages: []string{"The name field is required.", "Invalid e-mail."}}}
	got := Validation(With(context.Background(), nil, Portuguese), fields)
	if want := []string{"Confira este campo.", "E-mail inválido."}; !slices.Equal(got[0].Messages, want) {
		t.Errorf("got %q, want %q", got[0].Messages, want)
	}
	if fields[0].Messages[0] != "The name field is required." {
		t.Error("translating changed the original errors")
	}
}
