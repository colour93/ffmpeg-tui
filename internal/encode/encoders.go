package encode

import (
	"regexp"
	"strings"
)

var encoderLineRegex = regexp.MustCompile(`^\s*[A-Z\.]{6}\s+([a-zA-Z0-9_]+)\b`)

var hardwareEncodersByVendor = map[string][]string{
	"nvidia": {"h264_nvenc", "hevc_nvenc"},
	"amd":    {"h264_amf", "hevc_amf"},
	"intel":  {"h264_qsv", "hevc_qsv"},
}

var cpuEncoders = []string{"libx264", "libx265"}

// ParseEncoderList extracts encoder names from `ffmpeg -encoders` output.
func ParseEncoderList(output string) map[string]bool {
	available := make(map[string]bool)
	for _, line := range strings.Split(output, "\n") {
		matches := encoderLineRegex.FindStringSubmatch(line)
		if len(matches) != 2 {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(matches[1]))
		if name != "" {
			available[name] = true
		}
	}
	return available
}

// VideoEncoderOptions returns the selectable video encoders in UI order.
func VideoEncoderOptions(available map[string]bool, hwPreference []string) []string {
	options := []string{"copy"}
	seen := map[string]bool{"copy": true}

	addIfAvailable := func(name string) {
		name = strings.ToLower(strings.TrimSpace(name))
		if name == "" || seen[name] {
			return
		}
		if len(available) > 0 && !available[name] {
			return
		}
		options = append(options, name)
		seen[name] = true
	}

	for _, name := range cpuEncoders {
		addIfAvailable(name)
	}

	for _, vendor := range hwPreference {
		vendor = strings.ToLower(strings.TrimSpace(vendor))
		if vendor == "cpu" {
			continue
		}
		for _, encoder := range hardwareEncodersByVendor[vendor] {
			addIfAvailable(encoder)
		}
	}

	// Ensure unsupported preference lists still expose available hardware encoders.
	for _, encoders := range hardwareEncodersByVendor {
		for _, encoder := range encoders {
			addIfAvailable(encoder)
		}
	}

	return options
}

// AudioModeOptions returns selectable audio modes.
func AudioModeOptions() []string {
	return []string{"copy", "aac", "mp3"}
}

// OutputModeOptions returns selectable output target modes.
func OutputModeOptions() []string {
	return []string{
		string(OutputModeMuxed),
		string(OutputModeAudioOnly),
		string(OutputModeVideoOnly),
		string(OutputModeSplitAV),
	}
}

// IsHardwareEncoder reports whether encoder uses vendor hardware acceleration.
func IsHardwareEncoder(encoder string) bool {
	encoder = strings.ToLower(strings.TrimSpace(encoder))
	return strings.HasSuffix(encoder, "_nvenc") || strings.HasSuffix(encoder, "_amf") || strings.HasSuffix(encoder, "_qsv")
}
