package ui

import (
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestNormalizeSourcePathInput(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "trim surrounding quotes",
			input: `  "D:\media\test file.mp4"  `,
			want:  `D:\media\test file.mp4`,
		},
		{
			name:  "trim surrounding quotes for url",
			input: ` "https://example.com/video.mp4" `,
			want:  `https://example.com/video.mp4`,
		},
		{
			name:  "keep unmatched quote",
			input: `"D:\media\test.mp4`,
			want:  `"D:\media\test.mp4`,
		},
		{
			name:  "keep internal quotes",
			input: `D:\media\"quoted"\test.mp4`,
			want:  `D:\media\"quoted"\test.mp4`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := normalizeSourcePathInput(tc.input)
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestUpdateInputNormalizesQuotedPath(t *testing.T) {
	path := createTempMediaFile(t)
	m := NewModel(Dependencies{})
	m.input.SetValue(`"` + path + `"`)

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil {
		t.Fatalf("expected probe cmd")
	}
	if m.sourcePath != path {
		t.Fatalf("sourcePath = %q, want %q", m.sourcePath, path)
	}
	if m.stage != stageProbing {
		t.Fatalf("stage = %v, want %v", m.stage, stageProbing)
	}
}

func createTempMediaFile(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "input.mp4")
	if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
		t.Fatalf("write temp media file: %v", err)
	}
	return p
}
