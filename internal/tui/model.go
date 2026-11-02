package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"

	"rig/internal/config"
	"rig/internal/core"
	"rig/internal/harness"
	"rig/internal/policy"
	"rig/internal/store"
)

type entryKind int

const (
	entryUser entryKind = iota
	entryAssistant
	entryReasoning
	entryToolCall
	entryToolResult
	entryError
	entryNote
)

type entry struct {
	kind entryKind
	name string
	text string
	ok   bool
	at   time.Time
}

type approvalState struct {
	req   core.PermissionRequest
	reply chan core.Decision
}

type eventMsg struct{ ev core.Event }
type runDoneMsg struct{ err error }
type approvalMsg struct {
	req   core.PermissionRequest
	reply chan core.Decision
}

// Options configures a TUI run.
type Options struct {
	Config  config.Config
	Adapter harness.Adapter
	Session core.Session
	Store   store.Store
	Prompt  string
	Workdir string
	Version string
}

// Model is the Bubble Tea state.
type Model struct {
	cfg     config.Config
	adapter harness.Adapter
	session core.Session
	store   store.Store
	log     *store.Session
	version string
	workdir string

	viewport viewport.Model
	input    textarea.Model
	spinner  spinner.Model
	styles   styles

	entries []entry
	// cur indexes the assistant entry that is still receiving text, or -1.
	cur      int
	status   string
	usage    core.Usage
	approval *approvalState

	// pendingText buffers streamed text between animation ticks. Flushing on a
	// tick instead of on every event keeps the transcript from repainting
	// dozens of times per second while a fast adapter streams.
	pendingText string
	pendingAt   time.Time
	frame       int
	startedAt   time.Time

	running  bool
	cancel   context.CancelFunc
	program  *tea.Program
	ready    bool
	width    int
	height   int
	quitting bool
	err      error

	// Layout values are recomputed after every message, never inside View.
	contentWidth  int
	composerInner int
	composerLines int
	showRule      bool

	pendingPrompt string
}

func newModel(opts Options) *Model {
	input := textarea.New()
	input.Placeholder = "Ask rig to inspect the infrastructure…"
	input.Prompt = "❯ "
	input.ShowLineNumbers = false
	input.CharLimit = 0
	input.SetHeight(1)
	input.Focus()
	input.KeyMap.InsertNewline.SetKeys("ctrl+j")

	spin := spinner.New()
	spin.Spinner = spinner.MiniDot
	// 16 fps keeps streamed text flowing without repainting on every event.
	spin.Spinner.FPS = time.Second / 16

	m := &Model{
		cfg:      opts.Config,
		adapter:  opts.Adapter,
		session:  opts.Session,
		store:    opts.Store,
		version:  opts.Version,
		workdir:  opts.Workdir,
		input:    input,
		viewport: viewport.New(0, 0),
		spinner:  spin,
		styles:   newStyles(),
		cur:      -1,
	}
	m.input.FocusedStyle.Prompt = m.styles.accent
	m.input.Cursor.Style = m.styles.caret
	if opts.Prompt != "" {
		m.pendingPrompt = opts.Prompt
	}
	return m
}

// pendingPrompt is submitted by Init once the program is attached.
func (m *Model) Init() tea.Cmd {
	if m.pendingPrompt == "" {
		return nil
	}
	prompt := m.pendingPrompt
	m.pendingPrompt = ""
	return m.startRun(prompt)
}

// Run starts the TUI and blocks until it exits.
func Run(ctx context.Context, opts Options) error {
	m := newModel(opts)
	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithContext(ctx))
	m.program = p

	final, err := p.Run()
	if fm, ok := final.(*Model); ok {
		fm.close()
	}
	if err != nil {
		return err
	}
	return nil
}

func (m *Model) close() {
	if m.cancel != nil {
		m.cancel()
	}
	_ = m.log.Close()
}

// startRun kicks off one adapter turn in the background.
func (m *Model) startRun(prompt string) tea.Cmd {
	prompt = strings.TrimSpace(prompt)
	if prompt == "" || m.running {
		return nil
	}
	if m.log == nil {
		log, err := m.store.Create(m.session)
		if err != nil {
			m.err = err
			return nil
		}
		m.log = log
	}

	mode, err := policy.ParseMode(m.cfg.Permissions.Mode)
	if err != nil {
		mode = policy.Ask
	}
	engine := policy.Engine{
		Mode:  mode,
		Allow: m.cfg.Permissions.Allow,
		Deny:  m.cfg.Permissions.Deny,
	}

	m.running = true
	m.status = "starting"
	m.cur = -1
	m.pendingText = ""
	m.startedAt = time.Now()
	m.frame = 0
	m.err = nil
	m.entries = append(m.entries, entry{kind: entryUser, text: prompt, at: time.Now()})

	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel

	req := harness.Request{
		Prompt:       prompt,
		Workdir:      m.workdir,
		Model:        m.cfg.Model,
		SystemPrompt: m.cfg.System,
		SessionID:    m.session.ID,
		Policy:       engine,
		Approve:      m.approve,
	}

	program := m.program
	adapter := m.adapter
	go func() {
		err := adapter.Run(ctx, req, func(ev core.Event) {
			program.Send(eventMsg{ev: ev})
		})
		program.Send(runDoneMsg{err: err})
	}()

	m.refresh()
	return m.spinner.Tick
}

// approve is passed to the adapter and blocks until the UI answers.
func (m *Model) approve(ctx context.Context, req core.PermissionRequest) (core.Decision, error) {
	reply := make(chan core.Decision, 1)
	m.program.Send(approvalMsg{req: req, reply: reply})
	select {
	case d := <-reply:
		return d, nil
	case <-ctx.Done():
		return core.Decision{}, ctx.Err()
	}
}

func (m *Model) submit() tea.Cmd {
	text := strings.TrimSpace(m.input.Value())
	if text == "" || m.running {
		return nil
	}
	m.input.Reset()
	if strings.HasPrefix(text, "/") {
		return m.command(text)
	}
	return m.startRun(text)
}

func (m *Model) command(line string) tea.Cmd {
	fields := strings.Fields(line)
	name := strings.ToLower(fields[0])
	arg := strings.TrimSpace(strings.TrimPrefix(line, fields[0]))

	switch name {
	case "/quit", "/exit", "/q":
		m.quitting = true
		return tea.Quit
	case "/help", "/?":
		m.note("commands: /help · /clear · /mode <read-only|ask|allow> · /session · /usage · /quit")
	case "/clear":
		m.pendingText = ""
		m.entries = nil
		m.cur = -1
		m.usage = core.Usage{}
		m.note("transcript cleared; the event log on disk is untouched")
	case "/mode":
		mode, err := policy.ParseMode(arg)
		if err != nil {
			m.note(err.Error())
			break
		}
		m.cfg.Permissions.Mode = string(mode)
		m.note("permission mode is now " + string(mode))
	case "/session":
		m.note(fmt.Sprintf("session %s · adapter %s · log %s", m.session.ID, m.adapter.Name(), m.sessionDir()))
	case "/usage":
		m.note(fmt.Sprintf("tokens this session: %d in / %d out", m.usage.InputTokens, m.usage.OutputTokens))
	default:
		m.note("unknown command " + name + " — try /help")
	}
	m.refresh()
	return nil
}

func (m *Model) sessionDir() string {
	if m.log != nil {
		return m.log.Dir
	}
	return "(not created yet)"
}

func (m *Model) note(text string) {
	m.entries = append(m.entries, entry{kind: entryNote, text: text, at: time.Now()})
	m.refresh()
}
