package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"go.laravel.com/web"
)

const DefaultLocale = "en"

//go:embed lang/*.json
var langFiles embed.FS

var (
	translations     = loadTranslations()
	SupportedLocales = supportedLocales()
)

func loadTranslations() map[string]map[string]string {
	files, err := fs.Glob(langFiles, "lang/*.json")
	if err != nil {
		panic(err)
	}

	loaded := make(map[string]map[string]string, len(files))
	for _, file := range files {
		data, err := langFiles.ReadFile(file)
		if err != nil {
			panic(err)
		}

		messages := map[string]string{}
		if err := json.Unmarshal(data, &messages); err != nil {
			panic(fmt.Sprintf("i18n: invalid %s: %v", file, err))
		}
		loaded[strings.TrimSuffix(path.Base(file), ".json")] = messages
	}

	if _, ok := loaded[DefaultLocale]; !ok {
		panic("i18n: missing lang/" + DefaultLocale + ".json")
	}
	return loaded
}

func supportedLocales() []string {
	return slices.Sorted(maps.Keys(translations))
}

func Normalize(loc string) string {
	normalized := strings.ToLower(strings.TrimSpace(loc))
	if slices.Contains(SupportedLocales, normalized) {
		return normalized
	}
	return DefaultLocale
}

func FromRequest(r *web.Request) string {
	if r != nil && r.HasSession() {
		if loc, ok := r.Session().Value[string]("locale"); ok {
			return Normalize(loc)
		}
	}
	return DefaultLocale
}

func T(locale, key string, args ...any) string {
	loc := Normalize(locale)

	msg, ok := translations[loc][key]
	if !ok {
		msg, ok = translations[DefaultLocale][key]
		if !ok {
			return key
		}
	}

	if len(args) > 0 {
		return fmt.Sprintf(msg, args...)
	}
	return msg
}
