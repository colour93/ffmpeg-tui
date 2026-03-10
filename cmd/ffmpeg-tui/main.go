package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"ffmpeg-tui/internal/app"
	"ffmpeg-tui/internal/buildinfo"
	"ffmpeg-tui/internal/config"
	"ffmpeg-tui/internal/encode"
	"ffmpeg-tui/internal/execx"
	"ffmpeg-tui/internal/ui"
)

func main() {
	var configPath string
	var ffmpegPath string
	var ffprobePath string
	var inputPath string
	var lang string

	flag.StringVar(&configPath, "config", config.DefaultConfigPath(), "path to config JSON file")
	flag.StringVar(&ffmpegPath, "ffmpeg", "", "ffmpeg binary path override")
	flag.StringVar(&ffprobePath, "ffprobe", "", "ffprobe binary path override")
	flag.StringVar(&inputPath, "input", "", "optional source media path to probe immediately")
	flag.StringVar(&lang, "lang", "", "UI language override, e.g. en or zh-CN (default: system language)")
	flag.Parse()

	runner := execx.OSRunner{}
	boot, err := app.Bootstrap(context.Background(), runner, app.BootstrapOptions{
		ConfigPath:   configPath,
		FFmpegPath:   ffmpegPath,
		FFprobePath:  ffprobePath,
		InitialInput: inputPath,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "bootstrap failed: %v\n", err)
		os.Exit(1)
	}

	model := ui.NewModel(ui.Dependencies{
		Runner:              runner,
		FFmpegPath:          boot.FFmpegPath,
		FFprobePath:         boot.FFprobePath,
		AvailableEncoders:   boot.AvailableEncoders,
		VideoOptions:        boot.VideoOptions,
		AudioOptions:        boot.AudioOptions,
		OutputModes:         encode.OutputModeOptions(),
		Containers:          []string{"mp4", "mkv", "mov", "mp3"},
		DefaultOutputDir:    boot.Config.DefaultOutputDir,
		DefaultContainer:    boot.Config.DefaultContainer,
		DefaultVideoEncoder: boot.Config.DefaultVideoEncoder,
		DefaultAudioMode:    boot.Config.DefaultAudioMode,
		DefaultOutputMode:   boot.Config.DefaultOutputMode,
		InitialInput:        boot.InitialInput,
		Language:            lang,
		AppVersion:          buildinfo.Version,
		AppCommit:           buildinfo.Commit,
	})

	if err := ui.Run(model); err != nil {
		fmt.Fprintf(os.Stderr, "run ui failed: %v\n", err)
		os.Exit(1)
	}
}
