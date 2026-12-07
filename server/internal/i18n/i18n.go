// Package i18n translates the texts the server produces itself: notifications,
// log entries, descriptions of commands and Home Assistant entity names.
// (The web UI and the Android app translate their own texts.)
//
// The English text is the key. It is a fmt format string; translations must
// keep the same verbs and may reorder them with explicit argument indexes
// (%[2]s). A missing translation falls back to English.
//
// Adding a language: create <lang>.go with a catalog like de.go and register
// it in catalogs below.
package i18n

import "fmt"

var catalogs = map[string]map[string]string{
	"de": de,
}

// Languages lists the language codes with a catalog, plus English.
func Languages() []string {
	out := []string{"en"}
	for k := range catalogs {
		out = append(out, k)
	}

	return out
}

// Supported reports whether lang can be selected.
func Supported(lang string) bool {
	if lang == "en" {
		return true
	}

	_, ok := catalogs[lang]

	return ok
}

// T translates the English format string s into lang and formats it.
func T(lang, s string, args ...any) string {
	if c, ok := catalogs[lang]; ok {
		if v, ok := c[s]; ok {
			s = v
		}
	}

	if len(args) == 0 {
		return s
	}

	return fmt.Sprintf(s, args...)
}
