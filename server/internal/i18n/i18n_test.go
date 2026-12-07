package i18n

import (
	"regexp"
	"sort"
	"testing"
)

var verb = regexp.MustCompile(`%(\[\d+\])?[-+# 0]*\d*(\.\d+)?[a-zA-Z%]`)

func verbs(s string) []string {
	var out []string

	for _, m := range verb.FindAllString(s, -1) {
		// %[2]s and %s count as the same kind of verb.
		out = append(out, regexp.MustCompile(`\[\d+\]`).ReplaceAllString(m, ""))
	}

	sort.Strings(out)

	return out
}

// Every translation must keep the fmt verbs of its English key.
func TestCatalogVerbs(t *testing.T) {
	for lang, c := range catalogs {
		for k, v := range c {
			a, b := verbs(k), verbs(v)
			if len(a) != len(b) {
				t.Errorf("%s: %q → %q: verbs differ", lang, k, v)
				continue
			}

			for i := range a {
				if a[i] != b[i] {
					t.Errorf("%s: %q → %q: verbs differ", lang, k, v)
					break
				}
			}
		}
	}
}

func TestT(t *testing.T) {
	if got := T("de", "%s: unreachable", "Bedroom"); got != "Bedroom: nicht erreichbar" {
		t.Errorf("de: %q", got)
	}

	if got := T("en", "%s: unreachable", "Bedroom"); got != "Bedroom: unreachable" {
		t.Errorf("en: %q", got)
	}

	if got := T("xx", "no change"); got != "no change" {
		t.Errorf("fallback: %q", got)
	}
}
