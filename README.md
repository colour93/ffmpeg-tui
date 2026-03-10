# ffmpeg-tui

基于 Bubble Tea 的 ffmpeg tui

## 功能

- 通过 `os/exec` 启动 ffmpeg / ffprobe
- 输入本地路径或流地址后自动执行 ffprobe 并展示源信息
- 支持输出容器、视频编码、音频模式配置
- 支持输出模式切换：音视频合并、仅音频、仅视频、音视频分离双文件
- 支持高级参数中的剪辑与码率设置
- 支持硬件编码器

## 快速开始

1. 安装 `ffmpeg`/`ffprobe`，并保证可在 PATH 中找到（或用参数显式指定）
2. 启动：

```bash
go run ./cmd/ffmpeg-tui
```

### 参数

- `--config`：配置文件路径，默认 `~/.ffmpeg-tui.json`
- `--ffmpeg`：ffmpeg 路径
- `--ffprobe`：ffprobe 路径
- `--input`：启动后直接探测的源地址
- `--lang`：界面语言覆盖（`en` / `zh-CN`），默认自动识别系统语言

## 构建

```bash
VERSION=1.2.3
COMMIT=$(git rev-parse --short HEAD)
go build -o ffmpeg-tui \
  -ldflags "-X ffmpeg-tui/internal/buildinfo.Version=$VERSION -X ffmpeg-tui/internal/buildinfo.Commit=$COMMIT" \
  ./cmd/ffmpeg-tui
```

## 配置文件

```json
{
  "ffmpeg_path": "",
  "ffprobe_path": "",
  "default_output_dir": ".",
  "default_container": "mp4",
  "default_video_encoder": "copy",
  "default_audio_mode": "copy",
  "default_output_mode": "muxed",
  "hwaccel_preference": ["nvidia", "amd", "intel", "cpu"]
}
```

优先级：CLI 参数 > 配置文件 > PATH 自动发现
