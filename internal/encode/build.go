package encode

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
)

var allowedContainers = map[string]bool{
	"mp4": true,
	"mkv": true,
	"mov": true,
	"mp3": true,
}

// OutputMode defines how ffmpeg writes output streams.
type OutputMode string

const (
	OutputModeMuxed     OutputMode = "muxed"
	OutputModeAudioOnly OutputMode = "audio_only"
	OutputModeVideoOnly OutputMode = "video_only"
	OutputModeSplitAV   OutputMode = "split_av"
)

var allowedOutputModes = map[OutputMode]bool{
	OutputModeMuxed:     true,
	OutputModeAudioOnly: true,
	OutputModeVideoOnly: true,
	OutputModeSplitAV:   true,
}

// Options defines ffmpeg output/transcode parameters.
type Options struct {
	InputPath string

	OutputMode      OutputMode
	OutputPath      string
	VideoOutputPath string
	AudioOutputPath string
	Container       string

	VideoEncoder string
	AudioMode    string

	ClipStart        string
	ClipDuration     string
	VideoBitrateKbps string
	AudioBitrateKbps string
}

// ValidateOptions validates user-selected options before command construction.
func ValidateOptions(opts Options, availableEncoders map[string]bool) error {
	if strings.TrimSpace(opts.InputPath) == "" {
		return fmt.Errorf("input path is required")
	}

	outputMode := normalizeOutputMode(opts.OutputMode)
	if !allowedOutputModes[outputMode] {
		return fmt.Errorf("unsupported output mode %q", opts.OutputMode)
	}

	container := strings.ToLower(strings.TrimSpace(opts.Container))
	if !allowedContainers[container] {
		return fmt.Errorf("unsupported container %q", opts.Container)
	}
	if container == "mp3" && usesVideoStream(outputMode) {
		return fmt.Errorf("container mp3 only supports audio-only output mode")
	}

	if outputMode == OutputModeSplitAV {
		videoOutputPath := strings.TrimSpace(opts.VideoOutputPath)
		audioOutputPath := strings.TrimSpace(opts.AudioOutputPath)
		if videoOutputPath == "" {
			return fmt.Errorf("video output path is required")
		}
		if audioOutputPath == "" {
			return fmt.Errorf("audio output path is required")
		}
		if equivalentOutputPath(videoOutputPath, audioOutputPath) {
			return fmt.Errorf("video output path and audio output path must be different")
		}
		if err := validateOutputPathExt(videoOutputPath, videoOutputExtension(container), "video output"); err != nil {
			return err
		}
		if err := validateOutputPathExt(audioOutputPath, audioOutputExtension(container), "audio output"); err != nil {
			return err
		}
	} else {
		outputPath := strings.TrimSpace(opts.OutputPath)
		if outputPath == "" {
			return fmt.Errorf("output path is required")
		}
		if err := validateOutputPathExt(outputPath, primaryOutputExtension(outputMode, container), "output"); err != nil {
			return err
		}
	}

	if usesVideoStream(outputMode) {
		videoEncoder := strings.ToLower(strings.TrimSpace(opts.VideoEncoder))
		if videoEncoder == "" {
			return fmt.Errorf("video encoder is required")
		}
		if videoEncoder != "copy" && len(availableEncoders) > 0 && !availableEncoders[videoEncoder] {
			return fmt.Errorf("video encoder %q is not available on this machine", videoEncoder)
		}
		videoBitrate, err := normalizeBitrateKbps(opts.VideoBitrateKbps)
		if err != nil {
			return fmt.Errorf("invalid video bitrate: %w", err)
		}
		if videoEncoder == "copy" && videoBitrate != "" {
			return fmt.Errorf("video bitrate requires video re-encode, current video mode is copy")
		}
	}

	if usesAudioStream(outputMode) {
		audioMode := normalizeAudioMode(opts.AudioMode)
		if audioMode != "copy" && audioMode != "aac" && audioMode != "mp3" {
			return fmt.Errorf("unsupported audio mode %q", opts.AudioMode)
		}
		if primaryOutputExtension(outputMode, container) == "mp3" && audioMode == "aac" {
			return fmt.Errorf("audio mode aac cannot be used with mp3 output, use copy or mp3")
		}
		audioBitrate, err := normalizeBitrateKbps(opts.AudioBitrateKbps)
		if err != nil {
			return fmt.Errorf("invalid audio bitrate: %w", err)
		}
		if audioMode == "copy" && audioBitrate != "" {
			return fmt.Errorf("audio bitrate requires audio re-encode, current audio mode is copy")
		}
	}

	if err := validateTimeInput(opts.ClipStart, true); err != nil {
		return fmt.Errorf("invalid clip start: %w", err)
	}
	if err := validateTimeInput(opts.ClipDuration, false); err != nil {
		return fmt.Errorf("invalid clip duration: %w", err)
	}

	return nil
}

// BuildArgs converts options into ffmpeg args and optional warnings.
func BuildArgs(opts Options) ([]string, []string, error) {
	if strings.TrimSpace(opts.InputPath) == "" {
		return nil, nil, fmt.Errorf("input path is required")
	}

	outputMode := normalizeOutputMode(opts.OutputMode)
	if !allowedOutputModes[outputMode] {
		return nil, nil, fmt.Errorf("unsupported output mode %q", opts.OutputMode)
	}

	videoEncoder := strings.ToLower(strings.TrimSpace(opts.VideoEncoder))
	audioMode := normalizeAudioMode(opts.AudioMode)
	audioCodec := ffmpegAudioCodec(audioMode)
	videoBitrate := ""
	audioBitrate := ""
	var err error
	if usesVideoStream(outputMode) {
		videoBitrate, err = normalizeBitrateKbps(opts.VideoBitrateKbps)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid video bitrate: %w", err)
		}
	}
	if usesAudioStream(outputMode) {
		audioBitrate, err = normalizeBitrateKbps(opts.AudioBitrateKbps)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid audio bitrate: %w", err)
		}
	}

	args := []string{"-y"}
	if strings.TrimSpace(opts.ClipStart) != "" {
		args = append(args, "-ss", strings.TrimSpace(opts.ClipStart))
	}
	args = append(args, "-i", opts.InputPath)
	if strings.TrimSpace(opts.ClipDuration) != "" {
		args = append(args, "-t", strings.TrimSpace(opts.ClipDuration))
	}
	args = append(args, "-progress", "pipe:1", "-nostats")

	switch outputMode {
	case OutputModeMuxed:
		if strings.TrimSpace(opts.OutputPath) == "" {
			return nil, nil, fmt.Errorf("output path is required")
		}
		args = append(args, "-map", "0")
		args = append(args, "-c:v", videoEncoder)
		if videoEncoder != "copy" && videoBitrate != "" {
			args = append(args, "-b:v", videoBitrate+"k")
		}
		args = append(args, "-c:a", audioCodec)
		if audioMode != "copy" && audioBitrate != "" {
			args = append(args, "-b:a", audioBitrate+"k")
		}
		args = append(args, opts.OutputPath)
	case OutputModeAudioOnly:
		if strings.TrimSpace(opts.OutputPath) == "" {
			return nil, nil, fmt.Errorf("output path is required")
		}
		args = append(args, "-map", "0:a", "-vn", "-c:a", audioCodec)
		if audioMode != "copy" && audioBitrate != "" {
			args = append(args, "-b:a", audioBitrate+"k")
		}
		args = append(args, opts.OutputPath)
	case OutputModeVideoOnly:
		if strings.TrimSpace(opts.OutputPath) == "" {
			return nil, nil, fmt.Errorf("output path is required")
		}
		args = append(args, "-map", "0:v", "-an", "-c:v", videoEncoder)
		if videoEncoder != "copy" && videoBitrate != "" {
			args = append(args, "-b:v", videoBitrate+"k")
		}
		args = append(args, opts.OutputPath)
	case OutputModeSplitAV:
		videoOutputPath := strings.TrimSpace(opts.VideoOutputPath)
		audioOutputPath := strings.TrimSpace(opts.AudioOutputPath)
		if videoOutputPath == "" {
			return nil, nil, fmt.Errorf("video output path is required")
		}
		if audioOutputPath == "" {
			return nil, nil, fmt.Errorf("audio output path is required")
		}
		args = append(args, "-map", "0:v", "-an", "-c:v", videoEncoder)
		if videoEncoder != "copy" && videoBitrate != "" {
			args = append(args, "-b:v", videoBitrate+"k")
		}
		args = append(args, videoOutputPath)

		args = append(args, "-map", "0:a", "-vn", "-c:a", audioCodec)
		if audioMode != "copy" && audioBitrate != "" {
			args = append(args, "-b:a", audioBitrate+"k")
		}
		args = append(args, audioOutputPath)
	default:
		return nil, nil, fmt.Errorf("unsupported output mode %q", outputMode)
	}

	warnings := []string{}
	if (strings.TrimSpace(opts.ClipStart) != "" || strings.TrimSpace(opts.ClipDuration) != "") &&
		((usesVideoStream(outputMode) && videoEncoder == "copy") || (usesAudioStream(outputMode) && audioMode == "copy")) {
		warnings = append(warnings, "Clip accuracy is keyframe-limited when stream copy is enabled.")
	}
	if !usesVideoStream(outputMode) &&
		(strings.TrimSpace(opts.VideoBitrateKbps) != "" || (videoEncoder != "" && videoEncoder != "copy")) {
		warnings = append(warnings, "Video settings are ignored in audio-only mode.")
	}
	if !usesAudioStream(outputMode) &&
		(strings.TrimSpace(opts.AudioBitrateKbps) != "" || (audioMode != "" && audioMode != "copy")) {
		warnings = append(warnings, "Audio settings are ignored in video-only mode.")
	}

	return args, warnings, nil
}

func normalizeOutputMode(mode OutputMode) OutputMode {
	raw := strings.ToLower(strings.TrimSpace(string(mode)))
	if raw == "" {
		return OutputModeMuxed
	}
	return OutputMode(raw)
}

func normalizeAudioMode(mode string) string {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == "" {
		return "copy"
	}
	return mode
}

func ffmpegAudioCodec(mode string) string {
	mode = normalizeAudioMode(mode)
	switch mode {
	case "mp3":
		return "libmp3lame"
	default:
		return mode
	}
}

func usesVideoStream(mode OutputMode) bool {
	mode = normalizeOutputMode(mode)
	return mode == OutputModeMuxed || mode == OutputModeVideoOnly || mode == OutputModeSplitAV
}

func usesAudioStream(mode OutputMode) bool {
	mode = normalizeOutputMode(mode)
	return mode == OutputModeMuxed || mode == OutputModeAudioOnly || mode == OutputModeSplitAV
}

func primaryOutputExtension(mode OutputMode, container string) string {
	mode = normalizeOutputMode(mode)
	if mode == OutputModeAudioOnly {
		return audioOutputExtension(container)
	}
	return videoOutputExtension(container)
}

func videoOutputExtension(container string) string {
	return strings.ToLower(strings.TrimSpace(container))
}

func audioOutputExtension(container string) string {
	switch strings.ToLower(strings.TrimSpace(container)) {
	case "mp3":
		return "mp3"
	case "mkv":
		return "mka"
	case "mov", "mp4":
		return "m4a"
	default:
		return "m4a"
	}
}

func validateOutputPathExt(outputPath string, expectedExt string, label string) error {
	expectedExt = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(expectedExt), "."))
	if expectedExt == "" {
		return nil
	}
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(outputPath)), ".")
	if ext == "" || ext == expectedExt {
		return nil
	}
	return fmt.Errorf("%s extension .%s does not match expected .%s", label, ext, expectedExt)
}

func equivalentOutputPath(left string, right string) bool {
	left = strings.TrimSpace(left)
	right = strings.TrimSpace(right)
	if left == "" || right == "" {
		return false
	}
	return strings.EqualFold(filepath.Clean(left), filepath.Clean(right))
}

func validateTimeInput(raw string, allowZero bool) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}

	seconds, err := parseFlexibleDuration(raw)
	if err != nil {
		return err
	}
	if !allowZero && seconds <= 0 {
		return fmt.Errorf("must be greater than zero")
	}
	if allowZero && seconds < 0 {
		return fmt.Errorf("must be non-negative")
	}
	return nil
}

func parseFlexibleDuration(raw string) (float64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, nil
	}
	if strings.Contains(raw, ":") {
		parts := strings.Split(raw, ":")
		if len(parts) != 3 {
			return 0, fmt.Errorf("expected HH:MM:SS(.ms) format")
		}
		h, err := strconv.Atoi(parts[0])
		if err != nil || h < 0 {
			return 0, fmt.Errorf("invalid hours")
		}
		m, err := strconv.Atoi(parts[1])
		if err != nil || m < 0 || m > 59 {
			return 0, fmt.Errorf("invalid minutes")
		}
		s, err := strconv.ParseFloat(parts[2], 64)
		if err != nil || s < 0 || s >= 60 {
			return 0, fmt.Errorf("invalid seconds")
		}
		return float64(h*3600+m*60) + s, nil
	}

	seconds, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, fmt.Errorf("expected numeric seconds or HH:MM:SS(.ms)")
	}
	return seconds, nil
}

func normalizeBitrateKbps(raw string) (string, error) {
	raw = strings.TrimSpace(strings.ToLower(raw))
	if raw == "" {
		return "", nil
	}

	if strings.HasSuffix(raw, "kbps") {
		raw = strings.TrimSpace(strings.TrimSuffix(raw, "kbps"))
	} else if strings.HasSuffix(raw, "k") {
		raw = strings.TrimSpace(strings.TrimSuffix(raw, "k"))
	}

	v, err := strconv.Atoi(raw)
	if err != nil {
		return "", fmt.Errorf("expected integer kbps value")
	}
	if v <= 0 {
		return "", fmt.Errorf("must be greater than zero")
	}
	return strconv.Itoa(v), nil
}
