package ui

import "testing"

func TestFormatAppTitle(t *testing.T) {
	cases := []struct {
		name    string
		appName string
		version string
		commit  string
		want    string
	}{
		{
			name:    "name only",
			appName: "ffmpeg-tui",
			want:    "ffmpeg-tui",
		},
		{
			name:    "with version",
			appName: "ffmpeg-tui",
			version: "1.2.3",
			want:    "ffmpeg-tui v1.2.3",
		},
		{
			name:    "with version and short commit",
			appName: "ffmpeg-tui",
			version: "1.2.3",
			commit:  "abc1234",
			want:    "ffmpeg-tui v1.2.3 (abc1234)",
		},
		{
			name:    "truncate long commit",
			appName: "ffmpeg-tui",
			version: "1.2.3",
			commit:  "abcdef1234567890",
			want:    "ffmpeg-tui v1.2.3 (abcdef1)",
		},
		{
			name:    "ignore dev and unknown",
			appName: "ffmpeg-tui",
			version: "dev",
			commit:  "unknown",
			want:    "ffmpeg-tui",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := formatAppTitle(tc.appName, tc.version, tc.commit)
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
