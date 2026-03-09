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
}

// Options defines ffmpeg output/transcode parameters.
type Options struct {
	InputPath        string
	OutputPath       string
	Container        string
	VideoEncoder     string
	AudioMode        string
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
	if strings.TrimSpace(opts.OutputPath) == "" {
		return fmt.Errorf("output path is required")
	}
	container := strings.ToLower(strings.TrimSpace(opts.Container))
	if !allowedContainers[container] {
		return fmt.Errorf("unsupported container %q", opts.Container)
	}

	videoEncoder := strings.ToLower(strings.TrimSpace(opts.VideoEncoder))
	if videoEncoder == "" {
		return fmt.Errorf("video encoder is required")
	}
	if videoEncoder != "copy" && len(availableEncoders) > 0 && !availableEncoders[videoEncoder] {
		return fmt.Errorf("video encoder %q is not available on this machine", videoEncoder)
	}

	audioMode := strings.ToLower(strings.TrimSpace(opts.AudioMode))
	if audioMode != "copy" && audioMode != "aac" {
		return fmt.Errorf("unsupported audio mode %q", opts.AudioMode)
	}
	videoBitrate, err := normalizeBitrateKbps(opts.VideoBitrateKbps)
	if err != nil {
		return fmt.Errorf("invalid video bitrate: %w", err)
	}
	audioBitrate, err := normalizeBitrateKbps(opts.AudioBitrateKbps)
	if err != nil {
		return fmt.Errorf("invalid audio bitrate: %w", err)
	}
	if videoEncoder == "copy" && videoBitrate != "" {
		return fmt.Errorf("video bitrate requires video re-encode, current video mode is copy")
	}
	if audioMode == "copy" && audioBitrate != "" {
		return fmt.Errorf("audio bitrate requires audio re-encode, current audio mode is copy")
	}

	if err := validateTimeInput(opts.ClipStart, true); err != nil {
		return fmt.Errorf("invalid clip start: %w", err)
	}
	if err := validateTimeInput(opts.ClipDuration, false); err != nil {
		return fmt.Errorf("invalid clip duration: %w", err)
	}

	if ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(opts.OutputPath)), "."); ext != "" && ext != container {
		return fmt.Errorf("output extension .%s does not match selected container %s", ext, container)
	}

	return nil
}

// BuildArgs converts options into ffmpeg args and optional warnings.
func BuildArgs(opts Options) ([]string, []string, error) {
	if strings.TrimSpace(opts.InputPath) == "" {
		return nil, nil, fmt.Errorf("input path is required")
	}
	if strings.TrimSpace(opts.OutputPath) == "" {
		return nil, nil, fmt.Errorf("output path is required")
	}

	videoEncoder := strings.ToLower(strings.TrimSpace(opts.VideoEncoder))
	audioMode := strings.ToLower(strings.TrimSpace(opts.AudioMode))
	videoBitrate, err := normalizeBitrateKbps(opts.VideoBitrateKbps)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid video bitrate: %w", err)
	}
	audioBitrate, err := normalizeBitrateKbps(opts.AudioBitrateKbps)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid audio bitrate: %w", err)
	}

	args := []string{"-y"}
	if strings.TrimSpace(opts.ClipStart) != "" {
		args = append(args, "-ss", strings.TrimSpace(opts.ClipStart))
	}
	args = append(args, "-i", opts.InputPath)
	if strings.TrimSpace(opts.ClipDuration) != "" {
		args = append(args, "-t", strings.TrimSpace(opts.ClipDuration))
	}

	args = append(args, "-map", "0")
	args = append(args, "-c:v", videoEncoder)
	if videoEncoder != "copy" && videoBitrate != "" {
		args = append(args, "-b:v", videoBitrate+"k")
	}
	args = append(args, "-c:a", audioMode)
	if audioMode != "copy" && audioBitrate != "" {
		args = append(args, "-b:a", audioBitrate+"k")
	}
	args = append(args, "-progress", "pipe:1", "-nostats", opts.OutputPath)

	warnings := []string{}
	if (strings.TrimSpace(opts.ClipStart) != "" || strings.TrimSpace(opts.ClipDuration) != "") &&
		(videoEncoder == "copy" || audioMode == "copy") {
		warnings = append(warnings, "剪辑精度受关键帧限制(Clip Accuracy Is Keyframe Limited) when copy is enabled.")
	}

	return args, warnings, nil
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
