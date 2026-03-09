package probe

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// OutputRunner is the subset of runner needed by ffprobe execution.
type OutputRunner interface {
	RunOutput(ctx context.Context, binary string, args []string) (stdout string, stderr string, err error)
}

// Client probes media metadata using ffprobe.
type Client struct {
	Runner OutputRunner
	Binary string
}

// MediaInfo contains the key metadata shown in the UI.
type MediaInfo struct {
	FormatName string
	Duration   float64
	BitRate    int64

	VideoCodec string
	AudioCodec string
	Width      int
	Height     int
	FrameRate  string
}

type ffprobeResponse struct {
	Format struct {
		FormatName string `json:"format_name"`
		Duration   string `json:"duration"`
		BitRate    string `json:"bit_rate"`
	} `json:"format"`
	Streams []struct {
		CodecType    string `json:"codec_type"`
		CodecName    string `json:"codec_name"`
		Width        int    `json:"width"`
		Height       int    `json:"height"`
		AvgFrameRate string `json:"avg_frame_rate"`
		RFrameRate   string `json:"r_frame_rate"`
	} `json:"streams"`
}

// Probe executes ffprobe and parses output.
func (c Client) Probe(ctx context.Context, inputPath string) (MediaInfo, error) {
	if strings.TrimSpace(inputPath) == "" {
		return MediaInfo{}, fmt.Errorf("input path is required")
	}
	if strings.TrimSpace(c.Binary) == "" {
		return MediaInfo{}, fmt.Errorf("ffprobe binary is required")
	}
	if c.Runner == nil {
		return MediaInfo{}, fmt.Errorf("runner is required")
	}

	args := []string{
		"-v", "error",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		inputPath,
	}
	stdout, stderr, err := c.Runner.RunOutput(ctx, c.Binary, args)
	if err != nil {
		if strings.TrimSpace(stderr) != "" {
			return MediaInfo{}, fmt.Errorf("ffprobe failed: %w (%s)", err, strings.TrimSpace(stderr))
		}
		return MediaInfo{}, fmt.Errorf("ffprobe failed: %w", err)
	}
	return Parse(stdout)
}

// Parse converts ffprobe JSON into MediaInfo with missing-field tolerance.
func Parse(raw string) (MediaInfo, error) {
	var decoded ffprobeResponse
	if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
		return MediaInfo{}, fmt.Errorf("decode ffprobe json: %w", err)
	}

	info := MediaInfo{
		FormatName: strings.TrimSpace(decoded.Format.FormatName),
		Duration:   parseFloat(decoded.Format.Duration),
		BitRate:    parseInt64(decoded.Format.BitRate),
	}

	for _, stream := range decoded.Streams {
		switch stream.CodecType {
		case "video":
			if info.VideoCodec == "" {
				info.VideoCodec = stream.CodecName
			}
			if info.Width == 0 {
				info.Width = stream.Width
			}
			if info.Height == 0 {
				info.Height = stream.Height
			}
			if info.FrameRate == "" {
				frameRate := strings.TrimSpace(stream.AvgFrameRate)
				if frameRate == "" || frameRate == "0/0" {
					frameRate = strings.TrimSpace(stream.RFrameRate)
				}
				info.FrameRate = humanFrameRate(frameRate)
			}
		case "audio":
			if info.AudioCodec == "" {
				info.AudioCodec = stream.CodecName
			}
		}
	}

	return info, nil
}

func parseFloat(raw string) float64 {
	v, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil {
		return 0
	}
	return v
}

func parseInt64(raw string) int64 {
	v, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil {
		return 0
	}
	return v
}

func humanFrameRate(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "0/0" {
		return "unknown"
	}
	if strings.Contains(raw, "/") {
		parts := strings.Split(raw, "/")
		if len(parts) != 2 {
			return raw
		}
		num, err1 := strconv.ParseFloat(parts[0], 64)
		den, err2 := strconv.ParseFloat(parts[1], 64)
		if err1 != nil || err2 != nil || den == 0 {
			return raw
		}
		return fmt.Sprintf("%.2f fps", num/den)
	}
	f, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return raw
	}
	return fmt.Sprintf("%.2f fps", f)
}
