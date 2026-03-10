package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	DefaultContainer    = "mp4"
	DefaultVideoEncoder = "copy"
	DefaultAudioMode    = "copy"
	DefaultOutputMode   = "muxed"
)

var defaultHWAccelPreference = []string{"nvidia", "amd", "intel", "cpu"}

// Config stores persisted settings loaded from disk.
type Config struct {
	FFmpegPath          string   `json:"ffmpeg_path"`
	FFprobePath         string   `json:"ffprobe_path"`
	DefaultOutputDir    string   `json:"default_output_dir"`
	DefaultContainer    string   `json:"default_container"`
	DefaultVideoEncoder string   `json:"default_video_encoder"`
	DefaultAudioMode    string   `json:"default_audio_mode"`
	DefaultOutputMode   string   `json:"default_output_mode"`
	HWAccelPreference   []string `json:"hwaccel_preference"`
}

// CLIOverrides contains command-line values with highest priority.
type CLIOverrides struct {
	FFmpegPath  string
	FFprobePath string
}

// Defaults returns a baseline config for first run.
func Defaults() Config {
	return Config{
		DefaultOutputDir:    ".",
		DefaultContainer:    DefaultContainer,
		DefaultVideoEncoder: DefaultVideoEncoder,
		DefaultAudioMode:    DefaultAudioMode,
		DefaultOutputMode:   DefaultOutputMode,
		HWAccelPreference:   append([]string(nil), defaultHWAccelPreference...),
	}
}

// DefaultConfigPath returns the default config location in the user home.
func DefaultConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ".ffmpeg-tui.json"
	}
	return filepath.Join(home, ".ffmpeg-tui.json")
}

// Load reads config from disk. If the file does not exist, defaults are used.
func Load(path string) (Config, error) {
	cfg := Defaults()
	if path == "" {
		path = DefaultConfigPath()
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return Config{}, fmt.Errorf("read config %q: %w", path, err)
	}

	if len(strings.TrimSpace(string(data))) == 0 {
		return cfg, nil
	}

	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config %q: %w", path, err)
	}

	return Normalize(cfg), nil
}

// Merge applies CLI overrides on top of config values.
func Merge(cfg Config, cli CLIOverrides) Config {
	if strings.TrimSpace(cli.FFmpegPath) != "" {
		cfg.FFmpegPath = strings.TrimSpace(cli.FFmpegPath)
	}
	if strings.TrimSpace(cli.FFprobePath) != "" {
		cfg.FFprobePath = strings.TrimSpace(cli.FFprobePath)
	}
	return Normalize(cfg)
}

// Normalize fills missing fields and canonicalizes string values.
func Normalize(cfg Config) Config {
	if strings.TrimSpace(cfg.DefaultOutputDir) == "" {
		cfg.DefaultOutputDir = "."
	}
	if strings.TrimSpace(cfg.DefaultContainer) == "" {
		cfg.DefaultContainer = DefaultContainer
	}
	if strings.TrimSpace(cfg.DefaultVideoEncoder) == "" {
		cfg.DefaultVideoEncoder = DefaultVideoEncoder
	}
	if strings.TrimSpace(cfg.DefaultAudioMode) == "" {
		cfg.DefaultAudioMode = DefaultAudioMode
	}
	if strings.TrimSpace(cfg.DefaultOutputMode) == "" {
		cfg.DefaultOutputMode = DefaultOutputMode
	}

	cfg.DefaultContainer = strings.ToLower(strings.TrimSpace(cfg.DefaultContainer))
	cfg.DefaultVideoEncoder = strings.ToLower(strings.TrimSpace(cfg.DefaultVideoEncoder))
	cfg.DefaultAudioMode = strings.ToLower(strings.TrimSpace(cfg.DefaultAudioMode))
	cfg.DefaultOutputMode = strings.ToLower(strings.TrimSpace(cfg.DefaultOutputMode))
	cfg.FFmpegPath = strings.TrimSpace(cfg.FFmpegPath)
	cfg.FFprobePath = strings.TrimSpace(cfg.FFprobePath)

	if len(cfg.HWAccelPreference) == 0 {
		cfg.HWAccelPreference = append([]string(nil), defaultHWAccelPreference...)
	} else {
		normalized := make([]string, 0, len(cfg.HWAccelPreference))
		for _, item := range cfg.HWAccelPreference {
			v := strings.ToLower(strings.TrimSpace(item))
			if v == "" {
				continue
			}
			normalized = append(normalized, v)
		}
		if len(normalized) == 0 {
			normalized = append([]string(nil), defaultHWAccelPreference...)
		}
		cfg.HWAccelPreference = normalized
	}

	return cfg
}
