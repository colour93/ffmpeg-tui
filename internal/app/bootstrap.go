package app

import (
	"context"
	"fmt"
	"os"
	gexec "os/exec"
	"path/filepath"
	"strings"

	"ffmpeg-tui/internal/config"
	"ffmpeg-tui/internal/encode"
	"ffmpeg-tui/internal/execx"
)

// BootstrapOptions contains startup flags.
type BootstrapOptions struct {
	ConfigPath   string
	FFmpegPath   string
	FFprobePath  string
	InitialInput string
}

// BootstrapResult contains resolved startup dependencies.
type BootstrapResult struct {
	Config            config.Config
	FFmpegPath        string
	FFprobePath       string
	AvailableEncoders map[string]bool
	VideoOptions      []string
	AudioOptions      []string
	InitialInput      string
}

type lookPathFn func(file string) (string, error)

// Bootstrap loads config, resolves binaries, and discovers available encoders.
func Bootstrap(ctx context.Context, runner execx.Runner, opts BootstrapOptions) (BootstrapResult, error) {
	return bootstrap(ctx, runner, opts, gexec.LookPath)
}

func bootstrap(ctx context.Context, runner execx.Runner, opts BootstrapOptions, lookPath lookPathFn) (BootstrapResult, error) {
	if runner == nil {
		return BootstrapResult{}, fmt.Errorf("runner is required")
	}

	cfg, err := config.Load(opts.ConfigPath)
	if err != nil {
		return BootstrapResult{}, err
	}
	cfg = config.Merge(cfg, config.CLIOverrides{
		FFmpegPath:  opts.FFmpegPath,
		FFprobePath: opts.FFprobePath,
	})

	ffmpegPath, err := resolveBinary(cfg.FFmpegPath, "ffmpeg", lookPath)
	if err != nil {
		return BootstrapResult{}, fmt.Errorf("resolve ffmpeg: %w", err)
	}
	ffprobePath, err := resolveBinary(cfg.FFprobePath, "ffprobe", lookPath)
	if err != nil {
		return BootstrapResult{}, fmt.Errorf("resolve ffprobe: %w", err)
	}

	if err := validateBinary(ctx, runner, ffmpegPath); err != nil {
		return BootstrapResult{}, fmt.Errorf("validate ffmpeg: %w", err)
	}
	if err := validateBinary(ctx, runner, ffprobePath); err != nil {
		return BootstrapResult{}, fmt.Errorf("validate ffprobe: %w", err)
	}

	encoders, err := discoverEncoders(ctx, runner, ffmpegPath)
	if err != nil {
		return BootstrapResult{}, err
	}

	videoOptions := encode.VideoEncoderOptions(encoders, cfg.HWAccelPreference)
	audioOptions := encode.AudioModeOptions()

	return BootstrapResult{
		Config:            cfg,
		FFmpegPath:        ffmpegPath,
		FFprobePath:       ffprobePath,
		AvailableEncoders: encoders,
		VideoOptions:      videoOptions,
		AudioOptions:      audioOptions,
		InitialInput:      strings.TrimSpace(opts.InitialInput),
	}, nil
}

func resolveBinary(configured string, fallback string, lookPath lookPathFn) (string, error) {
	candidate := strings.TrimSpace(configured)
	if candidate == "" {
		candidate = fallback
	}

	if looksLikePath(candidate) {
		if _, err := os.Stat(candidate); err != nil {
			return "", fmt.Errorf("binary %q not found: %w", candidate, err)
		}
		return candidate, nil
	}

	resolved, err := lookPath(candidate)
	if err != nil {
		return "", fmt.Errorf("cannot find %q in PATH: %w", candidate, err)
	}
	return resolved, nil
}

func looksLikePath(value string) bool {
	if value == "" {
		return false
	}
	if filepath.IsAbs(value) {
		return true
	}
	if strings.ContainsRune(value, os.PathSeparator) {
		return true
	}
	if strings.ContainsRune(value, '/') || strings.ContainsRune(value, '\\') {
		return true
	}
	return len(value) > 1 && value[1] == ':'
}

func validateBinary(ctx context.Context, runner execx.Runner, binary string) error {
	_, stderr, err := runner.RunOutput(ctx, binary, []string{"-version"})
	if err != nil {
		if strings.TrimSpace(stderr) == "" {
			return err
		}
		return fmt.Errorf("%w (%s)", err, strings.TrimSpace(stderr))
	}
	return nil
}

func discoverEncoders(ctx context.Context, runner execx.Runner, ffmpegPath string) (map[string]bool, error) {
	stdout, stderr, err := runner.RunOutput(ctx, ffmpegPath, []string{"-encoders"})
	if err != nil {
		msg := strings.TrimSpace(stderr)
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("load ffmpeg encoders: %s", msg)
	}

	available := encode.ParseEncoderList(stdout + "\n" + stderr)
	if len(available) == 0 {
		return nil, fmt.Errorf("load ffmpeg encoders: no encoders discovered")
	}
	return available, nil
}
