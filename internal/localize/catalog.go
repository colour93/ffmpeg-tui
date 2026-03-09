package localize

import (
	"os"
	"strings"

	"golang.org/x/text/language"
)

var supportedTags = []language.Tag{
	language.English,
	language.SimplifiedChinese,
}

var matcher = language.NewMatcher(supportedTags)

type Catalog struct {
	tag      language.Tag
	messages map[string]string
}

func New(preferred string) Catalog {
	tag := matchLanguage(preferred)
	return Catalog{
		tag:      tag,
		messages: messagesFor(tag),
	}
}

func (c Catalog) Language() string {
	base, _ := c.tag.Base()
	if base.String() == "zh" {
		return "zh-CN"
	}
	return "en"
}

func (c Catalog) Text(key string) string {
	if v, ok := c.messages[key]; ok {
		return v
	}
	if v, ok := englishMessages[key]; ok {
		return v
	}
	return key
}

func matchLanguage(preferred string) language.Tag {
	candidates := make([]string, 0, 3)
	if strings.TrimSpace(preferred) != "" {
		candidates = append(candidates, preferred)
	}

	if system := detectSystemLanguage(); system != "" {
		candidates = append(candidates, system)
	}

	candidates = append(candidates, "en")

	for _, candidate := range candidates {
		tag, ok := parseAndMatch(candidate)
		if ok {
			return tag
		}
	}

	return language.English
}

func parseAndMatch(raw string) (language.Tag, bool) {
	normalized := normalizeLocale(raw)
	if normalized == "" {
		return language.English, false
	}

	tag, err := language.Parse(normalized)
	if err != nil {
		return language.English, false
	}
	base, _ := tag.Base()
	if base.String() != "en" && base.String() != "zh" {
		return language.English, false
	}

	matched, _, _ := matcher.Match(tag)
	return matched, true
}

func detectSystemLanguage() string {
	for _, key := range []string{
		"LC_ALL",
		"LC_MESSAGES",
		"LANGUAGE",
		"LANG",
	} {
		value := normalizeLocale(os.Getenv(key))
		if value != "" {
			return value
		}
	}

	return normalizeLocale(platformLocale())
}

func normalizeLocale(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}

	if idx := strings.IndexAny(raw, ".@"); idx >= 0 {
		raw = raw[:idx]
	}

	return strings.ReplaceAll(raw, "_", "-")
}
