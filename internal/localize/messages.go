package localize

import "golang.org/x/text/language"

var englishMessages = map[string]string{
	"app.title":     "ffmpeg-tui",
	"state.invalid": "invalid state",

	"subtitle.media_selection": "Media Selection",
	"subtitle.probing":         "Probing",
	"subtitle.workspace":       "Workspace",
	"subtitle.running":         "Running",
	"subtitle.completed":       "Completed",

	"error.prefix": "Error: %s",

	"input.title":  "Input Source",
	"input.prompt": "Enter a local media file path or a remote URL:",
	"input.footer": "Enter: probe source   q/esc: quit",

	"probing.body":    "Probing source media information...",
	"probing.source":  "Source: %s",
	"probing.command": "Command: ffprobe",
	"probing.footer":  "q/esc: quit",

	"editing.title":  "Editing",
	"editing.footer": "Enter: save value   esc: cancel edit",

	"source.panel_title": "Source Info",
	"source.input":       "Input: %s",
	"source.type":        "Type: %s",
	"source.format":      "Format: %s",
	"source.duration":    "Duration: %s",
	"source.bitrate":     "Bitrate: %s",
	"source.video_codec": "Video codec: %s",
	"source.resolution":  "Resolution: %s",
	"source.frame_rate":  "Frame rate: %s",
	"source.audio_codec": "Audio codec: %s",
	"source.type.local":  "local",
	"source.type.remote": "remote",

	"tab.target":   "Target",
	"tab.advanced": "Advanced",
	"tab.logs":     "Logs",

	"target.title":             "Target",
	"target.container":         "Container [c]: %s",
	"target.output_mode":       "Output mode [m]: %s",
	"target.video_encoder":     "Video encoder [v]: %s",
	"target.audio_mode":        "Audio mode [a]: %s",
	"target.output":            "Output [o]: %s",
	"target.video_output":      "Video output [o]: %s",
	"target.audio_output":      "Audio output [p]: %s",
	"target.actions":           "Actions",
	"target.edit_audio_output": "p: edit audio output path",
	"target.run":               "Enter/r: run",
	"target.back_input":        "i: return to source input",

	"output_mode.muxed":      "muxed A/V",
	"output_mode.audio_only": "audio only",
	"output_mode.video_only": "video only",
	"output_mode.split_av":   "split audio + video",

	"advanced.title":         "Advanced",
	"advanced.clip_start":    "Clip start [s]: %s",
	"advanced.clip_duration": "Clip duration [d]: %s",
	"advanced.video_bitrate": "Video bitrate kbps [v]: %s",
	"advanced.audio_bitrate": "Audio bitrate kbps [u]: %s",
	"advanced.notes":         "Notes",
	"advanced.note.bitrate":  "Bitrate only applies when transcoding.",
	"advanced.note.copy":     "copy + clip precision depends on keyframes.",

	"log.title":           "Logs",
	"log.status":          "Status: %s",
	"log.processed":       "Processed: %s",
	"log.speed":           "Speed: %s",
	"log.error":           "Error: %s",
	"log.warnings":        "Warnings:",
	"log.recent_output":   "Recent output:",
	"log.waiting_output":  "(waiting for output...)",
	"log.preview_error":   "Preview error: %s",
	"log.command_preview": "Command preview:",

	"footer.options.target":   "Tab/[ ]: switch tabs   c/m/v/a: cycle target options   o: edit output path   p: edit split audio path   Enter/r: run   i: edit source   q/esc: quit",
	"footer.options.advanced": "Tab/[ ]: switch tabs   s/d/v/u: edit advanced options   Enter/r: run   i: edit source   q/esc: quit",
	"footer.options.logs":     "Tab/[ ]: switch tabs   Enter/r: run   i: edit source   q/esc: quit",
	"footer.running":          "Tab/[ ]: switch tabs   x: cancel run   q/esc: quit",
	"footer.done":             "b: back to workspace   n: new task   i: change source   q/esc: quit",

	"placeholder.output_path":       "Output path",
	"placeholder.video_output_path": "Video output path",
	"placeholder.audio_output_path": "Audio output path",
	"placeholder.clip_start":        "Clip start, seconds or HH:MM:SS",
	"placeholder.clip_duration":     "Clip duration, seconds or HH:MM:SS",
	"placeholder.video_bitrate":     "Video bitrate kbps",
	"placeholder.audio_bitrate":     "Audio bitrate kbps",
	"prompt.input":                  "> ",
	"prompt.edit":                   "edit > ",
	"run.error.canceled":            "task canceled",
	"run.error.start_failed":        "start failed: %v",

	"status.running":   "running",
	"status.canceling": "canceling",
	"status.canceled":  "canceled",
	"status.failed":    "failed",
	"status.completed": "completed",
	"status.finishing": "finishing",
	"status.finished":  "finished",

	"validate.source_required":  "source path is required",
	"validate.cannot_access":    "cannot access source: %v",
	"validate.source_must_file": "source path must be a file",
}

var zhCNMessages = map[string]string{
	"app.title":     "ffmpeg-tui",
	"state.invalid": "状态异常",

	"subtitle.media_selection": "媒体输入",
	"subtitle.probing":         "探测中",
	"subtitle.workspace":       "工作台",
	"subtitle.running":         "执行中",
	"subtitle.completed":       "已完成",

	"error.prefix": "错误: %s",

	"input.title":  "输入源",
	"input.prompt": "请输入本地媒体文件路径或远程 URL：",
	"input.footer": "Enter: 探测源   q/esc: 退出",

	"probing.body":    "正在探测源媒体信息...",
	"probing.source":  "源: %s",
	"probing.command": "命令: ffprobe",
	"probing.footer":  "q/esc: 退出",

	"editing.title":  "编辑中",
	"editing.footer": "Enter: 保存   esc: 取消",

	"source.panel_title": "源信息",
	"source.input":       "输入: %s",
	"source.type":        "类型: %s",
	"source.format":      "格式: %s",
	"source.duration":    "时长: %s",
	"source.bitrate":     "码率: %s",
	"source.video_codec": "视频编码: %s",
	"source.resolution":  "分辨率: %s",
	"source.frame_rate":  "帧率: %s",
	"source.audio_codec": "音频编码: %s",
	"source.type.local":  "本地",
	"source.type.remote": "远程",

	"tab.target":   "目标",
	"tab.advanced": "高级",
	"tab.logs":     "日志",

	"target.title":             "目标参数",
	"target.container":         "容器 [c]: %s",
	"target.output_mode":       "输出模式 [m]: %s",
	"target.video_encoder":     "视频编码 [v]: %s",
	"target.audio_mode":        "音频模式 [a]: %s",
	"target.output":            "输出 [o]: %s",
	"target.video_output":      "视频输出 [o]: %s",
	"target.audio_output":      "音频输出 [p]: %s",
	"target.actions":           "操作",
	"target.edit_audio_output": "p: 编辑音频输出路径",
	"target.run":               "Enter/r: 开始执行",
	"target.back_input":        "i: 返回输入源",

	"output_mode.muxed":      "音视频合并",
	"output_mode.audio_only": "仅音频",
	"output_mode.video_only": "仅视频",
	"output_mode.split_av":   "音视频分离",

	"advanced.title":         "高级参数",
	"advanced.clip_start":    "剪辑起点 [s]: %s",
	"advanced.clip_duration": "剪辑时长 [d]: %s",
	"advanced.video_bitrate": "视频码率 kbps [v]: %s",
	"advanced.audio_bitrate": "音频码率 kbps [u]: %s",
	"advanced.notes":         "说明",
	"advanced.note.bitrate":  "码率仅在转码时生效。",
	"advanced.note.copy":     "copy + 剪辑精度依赖关键帧。",

	"log.title":           "日志",
	"log.status":          "状态: %s",
	"log.processed":       "已处理: %s",
	"log.speed":           "速度: %s",
	"log.error":           "错误: %s",
	"log.warnings":        "警告:",
	"log.recent_output":   "最近输出:",
	"log.waiting_output":  "(等待输出...)",
	"log.preview_error":   "预览错误: %s",
	"log.command_preview": "命令预览:",

	"footer.options.target":   "Tab/[ ]: 切换标签   c/m/v/a: 切换目标参数   o: 编辑输出路径   p: 编辑分离音频路径   Enter/r: 执行   i: 修改输入   q/esc: 退出",
	"footer.options.advanced": "Tab/[ ]: 切换标签   s/d/v/u: 编辑高级参数   Enter/r: 执行   i: 修改输入   q/esc: 退出",
	"footer.options.logs":     "Tab/[ ]: 切换标签   Enter/r: 执行   i: 修改输入   q/esc: 退出",
	"footer.running":          "Tab/[ ]: 切换标签   x: 取消任务   q/esc: 退出",
	"footer.done":             "b: 返回工作台   n: 新任务   i: 修改输入源   q/esc: 退出",

	"placeholder.output_path":       "输出路径",
	"placeholder.video_output_path": "视频输出路径",
	"placeholder.audio_output_path": "音频输出路径",
	"placeholder.clip_start":        "剪辑起点，秒或 HH:MM:SS",
	"placeholder.clip_duration":     "剪辑时长，秒或 HH:MM:SS",
	"placeholder.video_bitrate":     "视频码率 kbps",
	"placeholder.audio_bitrate":     "音频码率 kbps",
	"prompt.input":                  "> ",
	"prompt.edit":                   "编辑 > ",
	"run.error.canceled":            "任务已取消",
	"run.error.start_failed":        "启动失败: %v",

	"status.running":   "执行中",
	"status.canceling": "取消中",
	"status.canceled":  "已取消",
	"status.failed":    "失败",
	"status.completed": "完成",
	"status.finishing": "收尾中",
	"status.finished":  "结束",

	"validate.source_required":  "必须提供输入源路径",
	"validate.cannot_access":    "无法访问输入源: %v",
	"validate.source_must_file": "输入源路径必须是文件",
}

func messagesFor(tag language.Tag) map[string]string {
	base, _ := tag.Base()
	if base.String() == "zh" {
		return zhCNMessages
	}
	return englishMessages
}
