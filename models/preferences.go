package models

import "time"

// Preferences are a person's own settings, the same in every workspace. The
// JSON keys are the Preferências page's.
type Preferences struct {
	Theme      string `json:"theme"`
	Density    string `json:"density"`
	Notify     string `json:"notify"`
	Sound      bool   `json:"sound"`
	Email      bool   `json:"email"`
	QuietFrom  string `json:"quietFrom"`
	QuietTo    string `json:"quietTo"`
	EnterSends bool   `json:"enterSends"`
	// Timezone is the browser's, where the quiet hours count.
	Timezone string `json:"timezone"`
}

var DefaultPreferences = Preferences{
	Theme: "sistema", Density: "compacta", Notify: "mencoes", Sound: true,
	QuietFrom: "20:00", QuietTo: "08:00", EnterSends: true, Timezone: "America/Sao_Paulo",
}

// Location is the person's time zone, or UTC when it isn't one.
func (p Preferences) Location() *time.Location {
	loc, err := time.LoadLocation(p.Timezone)
	if err != nil {
		return time.UTC
	}

	return loc
}

// Prefs is the person's preferences, or the defaults until they save some.
func (u User) Prefs() Preferences {
	if u.Preferences == nil {
		return DefaultPreferences
	}

	return u.Preferences.V
}

// Quiet reports whether now falls in the quiet hours (Não perturbe), in the
// person's time zone. A window like 20:00–08:00 crosses midnight.
func (p Preferences) Quiet(now time.Time) bool {
	if p.QuietFrom == p.QuietTo {
		return false
	}
	if loc, err := time.LoadLocation(p.Timezone); err == nil {
		now = now.In(loc)
	}
	clock := now.Format("15:04")
	if p.QuietFrom < p.QuietTo {
		return clock >= p.QuietFrom && clock < p.QuietTo
	}

	return clock >= p.QuietFrom || clock < p.QuietTo
}
