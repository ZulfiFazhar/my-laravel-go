package i18n

import (
	"maps"
	"slices"
	"testing"
)

func TestLocalesHaveSameKeys(t *testing.T) {
	want := slices.Sorted(maps.Keys(translations[DefaultLocale]))

	for _, locale := range SupportedLocales {
		got := slices.Sorted(maps.Keys(translations[locale]))
		if !slices.Equal(want, got) {
			t.Errorf("lang/%s.json keys differ from lang/%s.json:\n got: %v\nwant: %v", locale, DefaultLocale, got, want)
		}
	}
}

func TestT(t *testing.T) {
	if got := T("id", "posts.created"); got != "Artikel berhasil dibuat." {
		t.Errorf("T(id) = %q", got)
	}
	if got := T("fr", "posts.created"); got != "Post created." {
		t.Errorf("unsupported locale should fall back to %s, got %q", DefaultLocale, got)
	}
	if got := T("en", "auth.throttle", 30); got != "Too many login attempts. Please try again in 30 seconds." {
		t.Errorf("T with args = %q", got)
	}
	if got := T("en", "missing.key"); got != "missing.key" {
		t.Errorf("missing key should return the key, got %q", got)
	}
}
