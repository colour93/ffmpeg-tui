package localize

import "testing"

func TestCatalogLanguageMatch(t *testing.T) {
	cases := []struct {
		name      string
		preferred string
		wantLang  string
	}{
		{name: "english", preferred: "en", wantLang: "en"},
		{name: "zhCN", preferred: "zh-CN", wantLang: "zh-CN"},
		{name: "zhLocaleWithEncoding", preferred: "zh_CN.UTF-8", wantLang: "zh-CN"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := New(tc.preferred)
			if c.Language() != tc.wantLang {
				t.Fatalf("got lang %q, want %q", c.Language(), tc.wantLang)
			}
		})
	}
}

func TestParseAndMatchUnsupportedLanguage(t *testing.T) {
	if _, ok := parseAndMatch("xx-YY"); ok {
		t.Fatalf("expected unsupported language to be rejected")
	}
}

func TestCatalogMessages(t *testing.T) {
	en := New("en")
	zh := New("zh-CN")

	if got := en.Text("status.running"); got != "running" {
		t.Fatalf("en running label = %q", got)
	}
	if got := zh.Text("status.running"); got != "执行中" {
		t.Fatalf("zh running label = %q", got)
	}
}
