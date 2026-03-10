package ui

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"ffmpeg-tui/internal/encode"
	"ffmpeg-tui/internal/execx"
	"ffmpeg-tui/internal/localize"
	"ffmpeg-tui/internal/probe"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type stage int

const (
	stageInput stage = iota
	stageProbing
	stageOptions
	stageRunning
	stageDone
)

type editField int

const (
	editNone editField = iota
	editClipStart
	editClipDuration
	editOutputPath
	editAudioOutputPath
	editVideoBitrate
	editAudioBitrate
)

type workspaceTab int

const (
	tabTarget workspaceTab = iota
	tabAdvanced
	tabLogs
	tabCount
)

var (
	appShellStyle = lipgloss.NewStyle().Padding(0, 1)

	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("212"))

	subtitleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("249"))

	tabStyle = lipgloss.NewStyle().
			Padding(0, 1).
			Foreground(lipgloss.Color("248"))

	activeTabStyle = lipgloss.NewStyle().
			Padding(0, 1).
			Bold(true).
			Foreground(lipgloss.Color("205"))

	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("240")).
			Padding(0, 1)

	footerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("247"))

	errorStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("203"))
)

type probeResultMsg struct {
	Info probe.MediaInfo
	Err  error
}

type runEventMsg struct {
	Event execx.StreamEvent
}

type runStreamClosedMsg struct{}

// Dependencies are required external services and startup values.
type Dependencies struct {
	Runner            execx.Runner
	FFmpegPath        string
	FFprobePath       string
	AvailableEncoders map[string]bool

	VideoOptions []string
	AudioOptions []string
	OutputModes  []string
	Containers   []string

	DefaultOutputDir    string
	DefaultContainer    string
	DefaultVideoEncoder string
	DefaultAudioMode    string
	DefaultOutputMode   string

	InitialInput string
	Language     string
	AppVersion   string
	AppCommit    string
}

// Model is the Bubble Tea state machine.
type Model struct {
	deps Dependencies
	loc  localize.Catalog

	stage     stage
	editing   editField
	activeTab workspaceTab

	input      textinput.Model
	sourcePath string

	mediaInfo probe.MediaInfo
	inputErr  string
	optionErr string
	runErr    string

	selectedContainer int
	selectedVideo     int
	selectedAudio     int
	selectedOutput    int

	clipStart        string
	clipDuration     string
	videoBitrateKbps string
	audioBitrateKbps string
	outputPath       string
	videoOutputPath  string
	audioOutputPath  string
	warnings         []string

	progressTime   string
	progressSpeed  string
	progressStatus string
	logs           []string

	runEvents <-chan execx.StreamEvent
	runCancel context.CancelFunc

	width  int
	height int
}

// NewModel builds a model ready to run.
func NewModel(deps Dependencies) *Model {
	if len(deps.Containers) == 0 {
		deps.Containers = []string{"mp4", "mkv", "mov"}
	}
	if len(deps.VideoOptions) == 0 {
		deps.VideoOptions = []string{"copy"}
	}
	if len(deps.AudioOptions) == 0 {
		deps.AudioOptions = []string{"copy", "aac"}
	}
	if len(deps.OutputModes) == 0 {
		deps.OutputModes = encode.OutputModeOptions()
	}
	if strings.TrimSpace(deps.DefaultOutputDir) == "" {
		deps.DefaultOutputDir = "."
	}

	ti := textinput.New()
	ti.Prompt = "> "
	ti.CharLimit = 4096
	ti.Focus()
	ti.SetValue(strings.TrimSpace(deps.InitialInput))

	model := &Model{
		deps: deps,
		loc:  localize.New(deps.Language),

		stage:     stageInput,
		editing:   editNone,
		activeTab: tabTarget,
		input:     ti,

		selectedContainer: indexOf(deps.Containers, strings.ToLower(strings.TrimSpace(deps.DefaultContainer))),
		selectedVideo:     indexOf(deps.VideoOptions, strings.ToLower(strings.TrimSpace(deps.DefaultVideoEncoder))),
		selectedAudio:     indexOf(deps.AudioOptions, strings.ToLower(strings.TrimSpace(deps.DefaultAudioMode))),
		selectedOutput:    indexOf(deps.OutputModes, strings.ToLower(strings.TrimSpace(deps.DefaultOutputMode))),

		width:  120,
		height: 40,
	}

	ti.Prompt = model.t("prompt.input")
	model.input = ti

	if model.selectedContainer < 0 {
		model.selectedContainer = 0
	}
	if model.selectedVideo < 0 {
		model.selectedVideo = 0
	}
	if model.selectedAudio < 0 {
		model.selectedAudio = 0
	}
	if model.selectedOutput < 0 {
		model.selectedOutput = indexOf(deps.OutputModes, string(encode.OutputModeMuxed))
		if model.selectedOutput < 0 {
			model.selectedOutput = 0
		}
	}

	return model
}

// Init implements tea.Model.
func (m *Model) Init() tea.Cmd {
	initial := normalizeSourcePathInput(m.input.Value())
	m.input.SetValue(initial)
	if initial == "" {
		return textinput.Blink
	}
	if err := m.validateInputPath(initial); err != nil {
		m.inputErr = err.Error()
		return textinput.Blink
	}
	m.sourcePath = initial
	m.stage = stageProbing
	return m.probeCmd(initial)
}

// Update implements tea.Model.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyMsg:
		if msg.Type == tea.KeyCtrlC {
			if m.stage == stageRunning && m.runCancel != nil {
				m.runCancel()
				m.progressStatus = "canceling"
				return m, nil
			}
			return m, tea.Quit
		}
	case progress.FrameMsg:
		var cmd tea.Cmd
		return m, cmd
	}

	switch m.stage {
	case stageInput:
		return m.updateInput(msg)
	case stageProbing:
		return m.updateProbing(msg)
	case stageOptions:
		return m.updateOptions(msg)
	case stageRunning:
		return m.updateRunning(msg)
	case stageDone:
		return m.updateDone(msg)
	default:
		return m, nil
	}
}

// View implements tea.Model.
func (m *Model) View() string {
	switch m.stage {
	case stageInput:
		return m.viewInput()
	case stageProbing:
		return m.viewProbing()
	case stageOptions:
		return m.viewOptions()
	case stageRunning:
		return m.viewRunning()
	case stageDone:
		return m.viewDone()
	default:
		return m.t("state.invalid")
	}
}

// Run starts the TUI program.
func Run(model *Model) error {
	if model == nil {
		return fmt.Errorf("model is required")
	}
	program := tea.NewProgram(model, tea.WithAltScreen())
	_, err := program.Run()
	return err
}

func (m *Model) t(key string) string {
	return m.loc.Text(key)
}

func (m *Model) tf(key string, args ...any) string {
	return fmt.Sprintf(m.t(key), args...)
}

func (m *Model) appTitle() string {
	return formatAppTitle(m.t("app.title"), m.deps.AppVersion, m.deps.AppCommit)
}

func (m *Model) updateInput(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc":
			return m, tea.Quit
		case "enter":
			path := normalizeSourcePathInput(m.input.Value())
			m.input.SetValue(path)
			if err := m.validateInputPath(path); err != nil {
				m.inputErr = err.Error()
				return m, nil
			}
			m.sourcePath = path
			m.inputErr = ""
			m.optionErr = ""
			m.runErr = ""
			m.stage = stageProbing
			return m, m.probeCmd(path)
		}
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m *Model) updateProbing(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "q" || msg.String() == "esc" {
			return m, tea.Quit
		}
	case probeResultMsg:
		if msg.Err != nil {
			m.stage = stageInput
			m.inputErr = msg.Err.Error()
			return m, nil
		}
		m.mediaInfo = msg.Info
		m.stage = stageOptions
		m.activeTab = tabTarget
		m.optionErr = ""
		m.runErr = ""
		m.ensureOutputPathsForMode()
		return m, nil
	}
	return m, nil
}

func (m *Model) updateOptions(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.editing != editNone {
		return m.updateEditor(msg)
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc":
			return m, tea.Quit
		case "i":
			m.stage = stageInput
			m.input.SetValue(m.sourcePath)
			m.input.Focus()
			m.activeTab = tabTarget
			return m, nil
		case "tab", "]", "l":
			m.nextTab()
			return m, nil
		case "shift+tab", "[", "h":
			m.prevTab()
			return m, nil
		case "1":
			m.activeTab = tabTarget
			return m, nil
		case "2":
			m.activeTab = tabAdvanced
			return m, nil
		case "3":
			m.activeTab = tabLogs
			return m, nil
		case "r", "enter":
			return m, m.startRun()
		}

		switch m.activeTab {
		case tabTarget:
			return m.updateTargetTab(msg)
		case tabAdvanced:
			return m.updateAdvancedTab(msg)
		default:
			return m, nil
		}
	}

	return m, nil
}

func (m *Model) updateTargetTab(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "c":
		m.selectedContainer = (m.selectedContainer + 1) % len(m.deps.Containers)
		m.ensureOutputExtensions()
		m.optionErr = ""
		return m, nil
	case "m":
		m.selectedOutput = (m.selectedOutput + 1) % len(m.deps.OutputModes)
		m.ensureOutputPathsForMode()
		m.optionErr = ""
		return m, nil
	case "v":
		m.selectedVideo = (m.selectedVideo + 1) % len(m.deps.VideoOptions)
		m.optionErr = ""
		return m, nil
	case "a":
		m.selectedAudio = (m.selectedAudio + 1) % len(m.deps.AudioOptions)
		m.optionErr = ""
		return m, nil
	case "o":
		if m.currentOutputMode() == string(encode.OutputModeSplitAV) {
			m.beginEdit(editOutputPath, m.canonicalOutputPath(m.videoOutputPath, m.videoOutputPath), m.t("placeholder.video_output_path"))
		} else {
			m.beginEdit(editOutputPath, m.canonicalOutputPath(m.outputPath, m.outputPath), m.t("placeholder.output_path"))
		}
		return m, nil
	case "p":
		if m.currentOutputMode() == string(encode.OutputModeSplitAV) {
			m.beginEdit(editAudioOutputPath, m.canonicalOutputPath(m.audioOutputPath, m.audioOutputPath), m.t("placeholder.audio_output_path"))
		}
		return m, nil
	default:
		return m, nil
	}
}

func (m *Model) updateAdvancedTab(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "s":
		m.beginEdit(editClipStart, m.clipStart, m.t("placeholder.clip_start"))
		return m, nil
	case "d":
		m.beginEdit(editClipDuration, m.clipDuration, m.t("placeholder.clip_duration"))
		return m, nil
	case "v":
		m.beginEdit(editVideoBitrate, m.videoBitrateKbps, m.t("placeholder.video_bitrate"))
		return m, nil
	case "u":
		m.beginEdit(editAudioBitrate, m.audioBitrateKbps, m.t("placeholder.audio_bitrate"))
		return m, nil
	default:
		return m, nil
	}
}

func (m *Model) updateEditor(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			m.stopEditing()
			return m, nil
		case "enter":
			value := strings.TrimSpace(m.input.Value())
			switch m.editing {
			case editClipStart:
				m.clipStart = value
			case editClipDuration:
				m.clipDuration = value
			case editOutputPath:
				mode := m.currentOutputMode()
				defaults := defaultModeOutputPaths(m.sourcePath, m.deps.DefaultOutputDir, m.currentContainer(), mode)
				if mode == string(encode.OutputModeSplitAV) {
					if value == "" {
						value = defaults.VideoPath
					}
					value = ensureExtension(value, m.currentContainer())
					m.videoOutputPath = m.canonicalOutputPath(value, m.videoOutputPath)
				} else {
					if value == "" {
						value = defaults.PrimaryPath
					}
					value = ensureExtension(value, primaryOutputExtension(mode, m.currentContainer()))
					m.outputPath = m.canonicalOutputPath(value, m.outputPath)
				}
			case editAudioOutputPath:
				if value == "" {
					defaults := defaultModeOutputPaths(m.sourcePath, m.deps.DefaultOutputDir, m.currentContainer(), m.currentOutputMode())
					value = defaults.AudioPath
				}
				value = ensureExtension(value, audioOutputExtension(m.currentContainer()))
				m.audioOutputPath = m.canonicalOutputPath(value, m.audioOutputPath)
			case editVideoBitrate:
				m.videoBitrateKbps = value
			case editAudioBitrate:
				m.audioBitrateKbps = value
			}
			m.optionErr = ""
			m.stopEditing()
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m *Model) updateRunning(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "x":
			if m.runCancel != nil {
				m.progressStatus = "canceling"
				m.runCancel()
			}
			return m, nil
		case "q", "esc":
			if m.runCancel != nil {
				m.progressStatus = "canceling"
				m.runCancel()
			}
			return m, nil
		case "tab", "]", "l":
			m.nextTab()
			return m, nil
		case "shift+tab", "[", "h":
			m.prevTab()
			return m, nil
		case "1":
			m.activeTab = tabTarget
			return m, nil
		case "2":
			m.activeTab = tabAdvanced
			return m, nil
		case "3":
			m.activeTab = tabLogs
			return m, nil
		}
	case runEventMsg:
		ev := msg.Event
		if ev.Line != "" {
			if ev.Stream == "stdout" && strings.Contains(ev.Line, "=") {
				m.consumeProgressLine(ev.Line)
			} else {
				m.appendLog(fmt.Sprintf("[%s] %s", ev.Stream, ev.Line))
			}
		}
		if ev.Err != nil && !ev.Done {
			m.appendLog(fmt.Sprintf("[%s] error: %v", ev.Stream, ev.Err))
		}
		if ev.Done {
			m.stage = stageDone
			if m.runCancel != nil {
				m.runCancel = nil
			}
			if ev.Err != nil {
				if errors.Is(ev.Err, context.Canceled) {
					m.runErr = m.t("run.error.canceled")
					m.progressStatus = "canceled"
				} else {
					m.runErr = ev.Err.Error()
					m.progressStatus = "failed"
				}
			} else {
				m.progressStatus = "completed"
			}
			return m, nil
		}
		return m, waitRunEvent(m.runEvents)
	case runStreamClosedMsg:
		m.stage = stageDone
		if m.progressStatus == "" {
			m.progressStatus = "finished"
		}
		return m, nil
	}

	return m, nil
}

func (m *Model) updateDone(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc":
			return m, tea.Quit
		case "n":
			m.stage = stageInput
			m.activeTab = tabTarget
			m.inputErr = ""
			m.optionErr = ""
			m.runErr = ""
			m.logs = nil
			m.warnings = nil
			m.progressSpeed = ""
			m.progressTime = ""
			m.progressStatus = ""
			m.clipStart = ""
			m.clipDuration = ""
			m.outputPath = ""
			m.videoOutputPath = ""
			m.audioOutputPath = ""
			m.videoBitrateKbps = ""
			m.audioBitrateKbps = ""
			m.input.SetValue("")
			m.input.Focus()
			return m, nil
		case "b":
			m.stage = stageOptions
			m.optionErr = ""
			return m, nil
		case "i":
			m.stage = stageInput
			m.input.SetValue(m.sourcePath)
			m.input.Focus()
			return m, nil
		case "tab", "]", "l":
			m.nextTab()
			return m, nil
		case "shift+tab", "[", "h":
			m.prevTab()
			return m, nil
		case "1":
			m.activeTab = tabTarget
			return m, nil
		case "2":
			m.activeTab = tabAdvanced
			return m, nil
		case "3":
			m.activeTab = tabLogs
			return m, nil
		}
	}
	return m, nil
}

func (m *Model) startRun() tea.Cmd {
	opts := m.currentEncodeOptions()

	if err := encode.ValidateOptions(opts, m.deps.AvailableEncoders); err != nil {
		m.optionErr = err.Error()
		return nil
	}

	args, warnings, err := encode.BuildArgs(opts)
	if err != nil {
		m.optionErr = err.Error()
		return nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	events, err := m.deps.Runner.RunStreaming(ctx, m.deps.FFmpegPath, args)
	if err != nil {
		cancel()
		m.optionErr = m.tf("run.error.start_failed", err)
		return nil
	}

	m.stage = stageRunning
	m.activeTab = tabLogs
	m.optionErr = ""
	m.runErr = ""
	m.warnings = warnings
	m.logs = nil
	m.progressTime = "0s"
	m.progressSpeed = "-"
	m.progressStatus = "running"
	m.runCancel = cancel
	m.runEvents = events

	return waitRunEvent(events)
}

func (m *Model) beginEdit(field editField, current string, placeholder string) {
	m.editing = field
	m.input.Prompt = m.t("prompt.edit")
	m.input.SetValue(current)
	m.input.Placeholder = placeholder
	m.input.Focus()
}

func (m *Model) stopEditing() {
	m.editing = editNone
	m.input.Prompt = m.t("prompt.input")
	m.input.Placeholder = ""
	m.input.Blur()
}

func (m *Model) probeCmd(path string) tea.Cmd {
	bin := m.deps.FFprobePath
	runner := m.deps.Runner
	return func() tea.Msg {
		client := probe.Client{
			Runner: runner,
			Binary: bin,
		}
		info, err := client.Probe(context.Background(), path)
		return probeResultMsg{Info: info, Err: err}
	}
}

func waitRunEvent(ch <-chan execx.StreamEvent) tea.Cmd {
	return func() tea.Msg {
		ev, ok := <-ch
		if !ok {
			return runStreamClosedMsg{}
		}
		return runEventMsg{Event: ev}
	}
}

func (m *Model) appendLog(line string) {
	line = strings.TrimSpace(line)
	if line == "" {
		return
	}
	m.logs = append(m.logs, line)
	if len(m.logs) > 200 {
		m.logs = m.logs[len(m.logs)-200:]
	}
}

func (m *Model) consumeProgressLine(line string) {
	parts := strings.SplitN(strings.TrimSpace(line), "=", 2)
	if len(parts) != 2 {
		m.appendLog("[stdout] " + line)
		return
	}
	key := parts[0]
	value := parts[1]

	switch key {
	case "out_time_ms":
		if micros, err := strconv.ParseInt(value, 10, 64); err == nil {
			m.progressTime = (time.Duration(micros) * time.Microsecond).Round(time.Millisecond).String()
		}
	case "speed":
		m.progressSpeed = value
	case "progress":
		if value == "end" {
			m.progressStatus = "finishing"
		}
	default:
		// Ignore other keys.
	}
}

func (m *Model) viewInput() string {
	lines := []string{
		m.t("input.title"),
		m.t("input.prompt"),
		m.input.View(),
	}
	if m.inputErr != "" {
		lines = append(lines, errorStyle.Render(m.tf("error.prefix", m.inputErr)))
	}

	return m.renderStandalone(
		m.t("subtitle.media_selection"),
		strings.Join(lines, "\n"),
		m.t("input.footer"),
	)
}

func (m *Model) viewProbing() string {
	body := strings.Join([]string{
		m.t("probing.body"),
		m.tf("probing.source", safeValue(m.sourcePath)),
		m.t("probing.command"),
	}, "\n")

	return m.renderStandalone(
		m.t("subtitle.probing"),
		body,
		m.t("probing.footer"),
	)
}

func (m *Model) viewOptions() string {
	right := m.activePane(false)
	extra := ""
	footer := m.optionsFooter()

	if m.editing != editNone {
		extra = m.renderPanel(strings.Join([]string{
			m.t("editing.title"),
			m.input.View(),
		}, "\n"), m.singlePanelWidth())
		footer = m.t("editing.footer")
	}

	return m.renderWorkspace(
		m.t("subtitle.workspace"),
		right,
		footer,
		m.optionErr,
		extra,
	)
}

func (m *Model) viewRunning() string {
	return m.renderWorkspace(
		m.t("subtitle.running"),
		m.activePane(true),
		m.t("footer.running"),
		m.runErr,
		"",
	)
}

func (m *Model) viewDone() string {
	return m.renderWorkspace(
		m.t("subtitle.completed"),
		m.activePane(false),
		m.t("footer.done"),
		m.runErr,
		"",
	)
}

func (m *Model) activePane(running bool) string {
	switch m.activeTab {
	case tabTarget:
		return m.viewTargetPane()
	case tabAdvanced:
		return m.viewAdvancedPane()
	default:
		return m.viewLogPane(running)
	}
}

func (m *Model) renderStandalone(subtitle string, body string, footer string) string {
	contentWidth := m.viewportWidth()
	bodySections := []string{
		titleStyle.Render(m.appTitle()),
		subtitleStyle.Width(contentWidth).Render(subtitle),
		m.renderPanel(body, m.singlePanelWidth()),
	}

	return m.renderWithFixedFooter(bodySections, footer)
}

func (m *Model) renderWorkspace(subtitle string, right string, footer string, err string, extra string) string {
	contentWidth := m.viewportWidth()
	sourcePanel := m.renderPanel(strings.Join([]string{
		m.t("source.panel_title"),
		m.viewSourcePane(),
	}, "\n"), m.singlePanelWidth())
	tabPanel := m.renderPanel(right, m.singlePanelWidth())

	bodySections := []string{
		titleStyle.Render(m.appTitle()),
		subtitleStyle.Width(contentWidth).Render(subtitle),
		sourcePanel,
		m.renderTabs(),
		tabPanel,
	}

	if err != "" {
		bodySections = append(bodySections, errorStyle.Render(m.tf("error.prefix", err)))
	}
	if strings.TrimSpace(extra) != "" {
		bodySections = append(bodySections, extra)
	}

	return m.renderWithFixedFooter(bodySections, footer)
}

func (m *Model) renderWithFixedFooter(bodySections []string, footer string) string {
	contentWidth := m.viewportWidth()
	body := appShellStyle.Render(strings.Join(bodySections, "\n"))
	footerBlock := appShellStyle.Render(footerStyle.Width(contentWidth).Render(footer))

	if m.height <= 0 {
		return body + "\n" + footerBlock
	}

	footerHeight := lipgloss.Height(footerBlock)
	bodyHeight := m.height - footerHeight
	if bodyHeight < 0 {
		bodyHeight = 0
	}

	fittedBody := fitToHeight(body, bodyHeight)
	if bodyHeight == 0 {
		return footerBlock
	}

	return fittedBody + "\n" + footerBlock
}

func fitToHeight(content string, height int) string {
	if height <= 0 {
		return ""
	}

	lines := strings.Split(content, "\n")
	if len(lines) > height {
		lines = lines[:height]
	}
	for len(lines) < height {
		lines = append(lines, "")
	}

	return strings.Join(lines, "\n")
}

func (m *Model) viewSourcePane() string {
	left := []string{
		m.tf("source.input", safeValue(m.sourcePath)),
		m.tf("source.type", m.sourceTypeLabel()),
		m.tf("source.format", safeValue(m.mediaInfo.FormatName)),
		m.tf("source.duration", m.durationLabel()),
		m.tf("source.bitrate", bitrateLabel(m.mediaInfo.BitRate)),
	}

	right := []string{
		m.tf("source.video_codec", safeValue(m.mediaInfo.VideoCodec)),
		m.tf("source.resolution", resolutionLabel(m.mediaInfo.Width, m.mediaInfo.Height)),
		m.tf("source.frame_rate", safeValue(m.mediaInfo.FrameRate)),
		m.tf("source.audio_codec", safeValue(m.mediaInfo.AudioCodec)),
	}

	return m.renderTextColumns(
		strings.Join(left, "\n"),
		strings.Join(right, "\n"),
		m.panelInnerWidth(m.singlePanelWidth()),
	)
}

func (m *Model) viewTargetPane() string {
	var lines []string
	lines = append(lines, m.t("target.title"))
	lines = append(lines, m.tf("target.container", m.currentContainer()))
	lines = append(lines, m.tf("target.output_mode", m.outputModeLabel()))
	lines = append(lines, m.tf("target.video_encoder", m.currentVideo()))
	lines = append(lines, m.tf("target.audio_mode", m.currentAudio()))
	if m.currentOutputMode() == string(encode.OutputModeSplitAV) {
		lines = append(lines, m.tf("target.video_output", safeValue(m.videoOutputPath)))
		lines = append(lines, m.tf("target.audio_output", safeValue(m.audioOutputPath)))
		lines = append(lines, m.t("target.edit_audio_output"))
	} else {
		lines = append(lines, m.tf("target.output", safeValue(m.outputPath)))
	}
	lines = append(lines, m.t("target.actions"))
	lines = append(lines, m.t("target.run"))
	lines = append(lines, m.t("target.back_input"))
	return strings.Join(lines, "\n")
}

func (m *Model) viewAdvancedPane() string {
	var lines []string
	lines = append(lines, m.t("advanced.title"))
	lines = append(lines, m.tf("advanced.clip_start", safeValue(m.clipStart)))
	lines = append(lines, m.tf("advanced.clip_duration", safeValue(m.clipDuration)))
	lines = append(lines, m.tf("advanced.video_bitrate", safeValue(m.videoBitrateKbps)))
	lines = append(lines, m.tf("advanced.audio_bitrate", safeValue(m.audioBitrateKbps)))
	lines = append(lines, m.t("advanced.notes"))
	lines = append(lines, m.t("advanced.note.bitrate"))
	lines = append(lines, m.t("advanced.note.copy"))
	return strings.Join(lines, "\n")
}

func (m *Model) viewLogPane(running bool) string {
	var lines []string
	lines = append(lines, m.t("log.title"))
	lines = append(lines, m.tf("log.status", m.statusLabel(m.progressStatus)))
	if running || m.stage == stageDone {
		lines = append(lines, m.tf("log.processed", safeValue(m.progressTime)))
		lines = append(lines, m.tf("log.speed", safeValue(m.progressSpeed)))
		if m.runErr != "" {
			lines = append(lines, m.tf("log.error", m.runErr))
		}
		if len(m.warnings) > 0 {
			lines = append(lines, m.t("log.warnings"))
			for _, warning := range m.warnings {
				lines = append(lines, "- "+warning)
			}
		}
		lines = append(lines, m.t("log.recent_output"))
		logs := m.logs
		if len(logs) > 12 {
			logs = logs[len(logs)-12:]
		}
		if len(logs) == 0 {
			lines = append(lines, m.t("log.waiting_output"))
		} else {
			lines = append(lines, logs...)
		}
		return strings.Join(lines, "\n")
	}

	cmd, warnings, err := m.previewCommand()
	if err != nil {
		lines = append(lines, m.tf("log.preview_error", err.Error()))
	} else {
		lines = append(lines, m.t("log.command_preview"))
		lines = append(lines, cmd)
	}
	if len(warnings) > 0 {
		lines = append(lines, m.t("log.warnings"))
		for _, warning := range warnings {
			lines = append(lines, "- "+warning)
		}
	}
	return strings.Join(lines, "\n")
}

func (m *Model) optionsFooter() string {
	switch m.activeTab {
	case tabTarget:
		return m.t("footer.options.target")
	case tabAdvanced:
		return m.t("footer.options.advanced")
	default:
		return m.t("footer.options.logs")
	}
}

func (m *Model) renderTabs() string {
	names := []string{
		m.t("tab.target"),
		m.t("tab.advanced"),
		m.t("tab.logs"),
	}
	parts := make([]string, 0, len(names))
	for idx, name := range names {
		if workspaceTab(idx) == m.activeTab {
			parts = append(parts, activeTabStyle.Render(name))
		} else {
			parts = append(parts, tabStyle.Render(name))
		}
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, parts...)
}

func (m *Model) viewportWidth() int {
	width := m.width
	if width <= 0 {
		width = 120
	}
	width -= appShellStyle.GetHorizontalFrameSize()
	if width < 24 {
		width = 24
	}
	return width
}

func (m *Model) singlePanelWidth() int {
	return m.viewportWidth()
}

func (m *Model) panelInnerWidth(outerWidth int) int {
	innerWidth := outerWidth - panelStyle.GetHorizontalFrameSize()
	if innerWidth < 1 {
		innerWidth = 1
	}
	return innerWidth
}

func (m *Model) renderPanel(content string, outerWidth int) string {
	if outerWidth < 1 {
		outerWidth = 1
	}

	innerWidth := m.panelInnerWidth(outerWidth)
	for innerWidth >= 1 {
		rendered := panelStyle.Width(innerWidth).Render(content)
		if lipgloss.Width(rendered) <= outerWidth {
			return rendered
		}
		innerWidth--
	}

	return panelStyle.Width(1).Render(content)
}

func (m *Model) renderTextColumns(left string, right string, width int) string {
	if width < 72 {
		return left + "\n" + right
	}

	gapWidth := 2
	columnWidth := (width - gapWidth) / 2
	if columnWidth < 24 {
		return left + "\n" + right
	}

	leftBlock := lipgloss.NewStyle().Width(columnWidth).Render(left)
	rightBlock := lipgloss.NewStyle().Width(columnWidth).Render(right)
	gap := strings.Repeat(" ", gapWidth)

	return lipgloss.JoinHorizontal(lipgloss.Top, leftBlock, gap, rightBlock)
}

func (m *Model) previewCommand() (string, []string, error) {
	opts := m.currentEncodeOptions()
	if err := encode.ValidateOptions(opts, m.deps.AvailableEncoders); err != nil {
		return "", nil, err
	}
	args, warnings, err := encode.BuildArgs(opts)
	if err != nil {
		return "", nil, err
	}
	return quoteArg(m.deps.FFmpegPath) + " " + joinQuotedArgs(args), warnings, nil
}

func (m *Model) currentEncodeOptions() encode.Options {
	return encode.Options{
		InputPath:       m.sourcePath,
		OutputMode:      encode.OutputMode(m.currentOutputMode()),
		OutputPath:      strings.TrimSpace(m.outputPath),
		VideoOutputPath: strings.TrimSpace(m.videoOutputPath),
		AudioOutputPath: strings.TrimSpace(m.audioOutputPath),
		Container:       m.currentContainer(),
		VideoEncoder:    m.currentVideo(),
		AudioMode:       m.currentAudio(),
		ClipStart:       m.clipStart,
		ClipDuration:    m.clipDuration,

		VideoBitrateKbps: m.videoBitrateKbps,
		AudioBitrateKbps: m.audioBitrateKbps,
	}
}

func (m *Model) currentContainer() string {
	if len(m.deps.Containers) == 0 {
		return "mp4"
	}
	return m.deps.Containers[m.selectedContainer%len(m.deps.Containers)]
}

func (m *Model) currentVideo() string {
	if len(m.deps.VideoOptions) == 0 {
		return "copy"
	}
	return m.deps.VideoOptions[m.selectedVideo%len(m.deps.VideoOptions)]
}

func (m *Model) currentAudio() string {
	if len(m.deps.AudioOptions) == 0 {
		return "copy"
	}
	return m.deps.AudioOptions[m.selectedAudio%len(m.deps.AudioOptions)]
}

func (m *Model) currentOutputMode() string {
	if len(m.deps.OutputModes) == 0 {
		return string(encode.OutputModeMuxed)
	}
	mode := strings.ToLower(strings.TrimSpace(m.deps.OutputModes[m.selectedOutput%len(m.deps.OutputModes)]))
	if mode == "" {
		return string(encode.OutputModeMuxed)
	}
	return mode
}

func (m *Model) outputModeLabel() string {
	switch m.currentOutputMode() {
	case string(encode.OutputModeMuxed):
		return m.t("output_mode.muxed")
	case string(encode.OutputModeAudioOnly):
		return m.t("output_mode.audio_only")
	case string(encode.OutputModeVideoOnly):
		return m.t("output_mode.video_only")
	case string(encode.OutputModeSplitAV):
		return m.t("output_mode.split_av")
	default:
		return m.currentOutputMode()
	}
}

func (m *Model) ensureOutputPathsForMode() {
	container := m.currentContainer()
	mode := m.currentOutputMode()
	defaults := defaultModeOutputPaths(m.sourcePath, m.deps.DefaultOutputDir, container, mode)

	switch mode {
	case string(encode.OutputModeSplitAV):
		if strings.TrimSpace(m.videoOutputPath) == "" {
			m.videoOutputPath = defaults.VideoPath
		} else {
			m.videoOutputPath = m.canonicalOutputPath(ensureExtension(m.videoOutputPath, container), m.videoOutputPath)
		}
		if strings.TrimSpace(m.audioOutputPath) == "" {
			m.audioOutputPath = defaults.AudioPath
		} else {
			m.audioOutputPath = m.canonicalOutputPath(ensureExtension(m.audioOutputPath, audioOutputExtension(container)), m.audioOutputPath)
		}
	default:
		if strings.TrimSpace(m.outputPath) == "" {
			m.outputPath = defaults.PrimaryPath
		} else {
			m.outputPath = m.canonicalOutputPath(ensureExtension(m.outputPath, primaryOutputExtension(mode, container)), m.outputPath)
		}
	}
}

func (m *Model) ensureOutputExtensions() {
	container := m.currentContainer()
	mode := m.currentOutputMode()
	if strings.TrimSpace(m.outputPath) != "" {
		m.outputPath = m.canonicalOutputPath(ensureExtension(m.outputPath, primaryOutputExtension(mode, container)), m.outputPath)
	}
	if strings.TrimSpace(m.videoOutputPath) != "" {
		m.videoOutputPath = m.canonicalOutputPath(ensureExtension(m.videoOutputPath, container), m.videoOutputPath)
	}
	if strings.TrimSpace(m.audioOutputPath) != "" {
		m.audioOutputPath = m.canonicalOutputPath(ensureExtension(m.audioOutputPath, audioOutputExtension(container)), m.audioOutputPath)
	}
}

func (m *Model) nextTab() {
	m.activeTab = workspaceTab((int(m.activeTab) + 1) % int(tabCount))
}

func (m *Model) prevTab() {
	m.activeTab = workspaceTab((int(m.activeTab) - 1 + int(tabCount)) % int(tabCount))
}

func (m *Model) sourceTypeLabel() string {
	if isRemoteSource(m.sourcePath) {
		return m.t("source.type.remote")
	}
	return m.t("source.type.local")
}

func (m *Model) durationLabel() string {
	if m.mediaInfo.Duration <= 0 {
		return "-"
	}
	return fmt.Sprintf("%.2fs", m.mediaInfo.Duration)
}

type outputPathDefaults struct {
	PrimaryPath string
	VideoPath   string
	AudioPath   string
}

func defaultModeOutputPaths(sourcePath string, outputDir string, container string, mode string) outputPathDefaults {
	base := sourceBaseName(sourcePath)
	if base == "" {
		base = "output"
	}
	outputDir = resolveOutputDir(sourcePath, outputDir)
	audioExt := audioOutputExtension(container)
	primaryExt := primaryOutputExtension(mode, container)

	defaults := outputPathDefaults{
		PrimaryPath: filepath.Join(outputDir, fmt.Sprintf("%s_out.%s", base, primaryExt)),
		VideoPath:   filepath.Join(outputDir, fmt.Sprintf("%s_video.%s", base, container)),
		AudioPath:   filepath.Join(outputDir, fmt.Sprintf("%s_audio.%s", base, audioExt)),
	}

	return defaults
}

func defaultOutputPath(sourcePath string, outputDir string, container string) string {
	return defaultModeOutputPaths(sourcePath, outputDir, container, string(encode.OutputModeMuxed)).PrimaryPath
}

func primaryOutputExtension(mode string, container string) string {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == string(encode.OutputModeAudioOnly) {
		return audioOutputExtension(container)
	}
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

func sourceBaseName(sourcePath string) string {
	sourcePath = strings.TrimSpace(sourcePath)
	if sourcePath == "" {
		return ""
	}
	if isRemoteSource(sourcePath) {
		parsed, err := url.Parse(sourcePath)
		if err == nil {
			name := strings.TrimSuffix(path.Base(parsed.Path), path.Ext(parsed.Path))
			if name != "" && name != "." && name != "/" {
				return sanitizeName(name)
			}
			if parsed.Host != "" {
				return sanitizeName(parsed.Host)
			}
		}
	}
	base := filepath.Base(sourcePath)
	return sanitizeName(strings.TrimSuffix(base, filepath.Ext(base)))
}

func sanitizeName(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	replacer := strings.NewReplacer(
		":", "_",
		"/", "_",
		"\\", "_",
		"?", "_",
		"&", "_",
		"=", "_",
		"#", "_",
		"*", "_",
		"\"", "_",
		"<", "_",
		">", "_",
		"|", "_",
	)
	raw = replacer.Replace(raw)
	raw = strings.Trim(raw, " ._")
	if raw == "" {
		return "source"
	}
	return raw
}

func ensureExtension(path string, extension string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	extension = strings.TrimSpace(extension)
	if extension == "" {
		return path
	}
	currentExt := filepath.Ext(path)
	if currentExt == "" {
		return path + "." + extension
	}
	return strings.TrimSuffix(path, currentExt) + "." + extension
}

func (m *Model) canonicalOutputPath(path string, currentPath string) string {
	path = strings.TrimSpace(path)
	if path == "" || isSpecialOutputTarget(path) {
		return path
	}
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}

	baseDir := ""
	currentPath = strings.TrimSpace(currentPath)
	if currentPath != "" && !isSpecialOutputTarget(currentPath) {
		if filepath.IsAbs(currentPath) {
			baseDir = filepath.Dir(currentPath)
		} else {
			baseDir = filepath.Dir(filepath.Join(resolveOutputDir(m.sourcePath, m.deps.DefaultOutputDir), currentPath))
		}
	}
	if baseDir == "" {
		baseDir = resolveOutputDir(m.sourcePath, m.deps.DefaultOutputDir)
	}

	return filepath.Clean(filepath.Join(baseDir, path))
}

func resolveOutputDir(sourcePath string, outputDir string) string {
	outputDir = strings.TrimSpace(outputDir)
	if outputDir == "" || outputDir == "." {
		if dir, ok := sourceLocalDir(sourcePath); ok {
			return dir
		}
		if outputDir == "" {
			outputDir = "."
		}
	}
	if isSpecialOutputTarget(outputDir) {
		return outputDir
	}
	if filepath.IsAbs(outputDir) {
		return filepath.Clean(outputDir)
	}
	abs, err := filepath.Abs(outputDir)
	if err != nil {
		return filepath.Clean(outputDir)
	}
	return filepath.Clean(abs)
}

func sourceLocalDir(sourcePath string) (string, bool) {
	sourcePath = strings.TrimSpace(sourcePath)
	if sourcePath == "" || isRemoteSource(sourcePath) || isSpecialOutputTarget(sourcePath) {
		return "", false
	}

	if !filepath.IsAbs(sourcePath) {
		abs, err := filepath.Abs(sourcePath)
		if err != nil {
			return "", false
		}
		sourcePath = abs
	}

	dir := filepath.Dir(sourcePath)
	if strings.TrimSpace(dir) == "" || dir == "." {
		return "", false
	}
	return filepath.Clean(dir), true
}

func isSpecialOutputTarget(path string) bool {
	lower := strings.ToLower(strings.TrimSpace(path))
	if lower == "" {
		return false
	}
	if lower == "-" {
		return true
	}
	if strings.Contains(lower, "://") {
		return true
	}
	return strings.HasPrefix(lower, "pipe:") || strings.HasPrefix(lower, "fd:")
}

func (m *Model) validateInputPath(path string) error {
	path = normalizeSourcePathInput(path)
	if path == "" {
		return errors.New(m.t("validate.source_required"))
	}
	if isRemoteSource(path) {
		return nil
	}
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf(m.t("validate.cannot_access"), err)
	}
	if info.IsDir() {
		return errors.New(m.t("validate.source_must_file"))
	}
	return nil
}

func normalizeSourcePathInput(path string) string {
	path = strings.TrimSpace(path)
	if len(path) >= 2 && strings.HasPrefix(path, "\"") && strings.HasSuffix(path, "\"") {
		path = strings.TrimSpace(path[1 : len(path)-1])
	}
	return path
}

func isRemoteSource(source string) bool {
	source = strings.TrimSpace(strings.ToLower(source))
	if source == "" {
		return false
	}

	for _, prefix := range []string{
		"http://", "https://", "rtsp://", "rtmp://", "srt://", "udp://", "tcp://", "ftp://", "file://",
	} {
		if strings.HasPrefix(source, prefix) {
			return true
		}
	}
	return false
}

func joinQuotedArgs(args []string) string {
	out := make([]string, 0, len(args))
	for _, arg := range args {
		out = append(out, quoteArg(arg))
	}
	return strings.Join(out, " ")
}

func quoteArg(arg string) string {
	arg = strings.TrimSpace(arg)
	if arg == "" {
		return "\"\""
	}
	if strings.ContainsAny(arg, " \t\"") {
		arg = strings.ReplaceAll(arg, "\"", "\\\"")
		return "\"" + arg + "\""
	}
	return arg
}

func safeValue(v string) string {
	if strings.TrimSpace(v) == "" {
		return "-"
	}
	return v
}

func bitrateLabel(v int64) string {
	if v <= 0 {
		return "-"
	}
	return fmt.Sprintf("%d", v)
}

func resolutionLabel(width int, height int) string {
	if width <= 0 || height <= 0 {
		return "-"
	}
	return fmt.Sprintf("%dx%d", width, height)
}

func (m *Model) statusLabel(raw string) string {
	switch raw {
	case "running":
		return m.t("status.running")
	case "canceling":
		return m.t("status.canceling")
	case "canceled":
		return m.t("status.canceled")
	case "failed":
		return m.t("status.failed")
	case "completed":
		return m.t("status.completed")
	case "finishing":
		return m.t("status.finishing")
	case "finished":
		return m.t("status.finished")
	default:
		return safeValue(raw)
	}
}

func formatAppTitle(appName string, version string, commit string) string {
	appName = strings.TrimSpace(appName)
	if appName == "" {
		appName = "app"
	}

	version = strings.TrimSpace(version)
	commit = strings.TrimSpace(commit)

	if strings.EqualFold(version, "unknown") || strings.EqualFold(version, "dev") {
		version = ""
	}
	if strings.EqualFold(commit, "unknown") {
		commit = ""
	}

	if len(commit) > 7 {
		commit = commit[:7]
	}

	suffix := ""
	if version != "" {
		suffix = " v" + version
	}
	if commit != "" {
		if suffix == "" {
			suffix = " (" + commit + ")"
		} else {
			suffix += " (" + commit + ")"
		}
	}

	return appName + suffix
}

func indexOf(values []string, target string) int {
	target = strings.ToLower(strings.TrimSpace(target))
	if target == "" {
		return -1
	}
	for i, value := range values {
		if strings.ToLower(strings.TrimSpace(value)) == target {
			return i
		}
	}
	return -1
}
