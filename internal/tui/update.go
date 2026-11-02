package tui

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"

	"rig/internal/core"
)

// Update keeps the layout in sync after every message, so View stays a pure
// function of the model and the terminal never sees a half-sized frame.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	next, cmd := m.update(msg)
	if m.ready {
		m.relayout()
	}
	return next, cmd
}

func (m *Model) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.ready = true
		m.relayout()
		m.refresh()
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)

	case eventMsg:
		m.handleEvent(msg.ev)
		return m, nil

	case approvalMsg:
		m.flushPending()
		m.status = "waiting for approval"
		m.approval = &approvalState{req: msg.req, reply: msg.reply}
		m.refresh()
		return m, nil

	case runDoneMsg:
		m.finishRun(msg.err)
		return m, nil

	case spinner.TickMsg:
		if !m.running {
			return m, nil
		}
		m.frame++
		m.flushPending()
		// The caret blinks every eighth frame; refreshing only on a visible
		// change keeps idle turns from repainting the transcript.
		if m.frame%8 == 0 {
			m.refresh()
		}
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m *Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	if m.approval != nil {
		switch key {
		case "y", "Y":
			m.answerApproval(true, false)
		case "a", "A":
			m.answerApproval(true, true)
		case "n", "N", "esc", "ctrl+c":
			m.answerApproval(false, false)
		}
		return m, nil
	}

	switch key {
	case "ctrl+c", "ctrl+d":
		if m.running {
			if m.cancel != nil {
				m.cancel()
			}
			m.status = "cancelling"
			return m, nil
		}
		m.quitting = true
		return m, tea.Quit

	case "enter":
		return m, m.submit()

	case "pgup", "pgdown", "home", "end":
		var cmd tea.Cmd
		m.viewport, cmd = m.viewport.Update(msg)
		return m, cmd
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m *Model) answerApproval(approved, remember bool) {
	if m.approval == nil {
		return
	}
	m.approval.reply <- core.Decision{Approved: approved, Remember: remember}
	verdict := "approved"
	if !approved {
		verdict = "denied"
	}
	if remember {
		verdict += " (always)"
	}
	m.entries = append(m.entries, entry{
		kind: entryNote,
		text: verdict + " " + m.approval.req.Tool,
	})
	m.approval = nil
	m.status = "working"
	m.refresh()
}

func (m *Model) finishRun(err error) {
	m.flushPending()
	m.running = false
	m.cancel = nil
	m.approval = nil
	m.cur = -1
	m.pendingText = ""
	m.status = ""
	m.startedAt = time.Time{}

	switch {
	case err == nil:
	case errors.Is(err, context.Canceled):
		m.entries = append(m.entries, entry{kind: entryNote, text: "run cancelled"})
	default:
		m.entries = append(m.entries, entry{kind: entryError, text: err.Error()})
	}
	m.refresh()
}

func (m *Model) handleEvent(ev core.Event) {
	if m.log != nil {
		_ = m.log.Append(ev)
	}

	// Text is the only kind that arrives in a rapid stream. Buffering it keeps
	// event order intact: any other event flushes what came before it.
	if ev.Kind != core.KindText {
		m.flushPending()
	}

	switch ev.Kind {
	case core.KindStatus:
		m.status = ev.Status
		m.refresh()

	case core.KindText:
		if m.pendingText == "" {
			m.pendingAt = ev.At
		}
		m.pendingText += ev.Text

	case core.KindReasoning:
		m.entries = append(m.entries, entry{kind: entryReasoning, text: strings.TrimSpace(ev.Text), at: ev.At})
		m.cur = -1

	case core.KindToolCall:
		if ev.Tool != nil {
			m.entries = append(m.entries, entry{
				kind: entryToolCall,
				name: ev.Tool.Name,
				text: compactInput(ev.Tool.Input),
				at:   ev.At,
			})
			m.cur = -1
		}

	case core.KindToolResult:
		if ev.Result != nil {
			m.entries = append(m.entries, entry{
				kind: entryToolResult,
				name: ev.Result.Name,
				text: strings.TrimRight(ev.Result.Output, "\n"),
				ok:   ev.Result.OK,
				at:   ev.At,
			})
			m.cur = -1
		}

	case core.KindError:
		m.entries = append(m.entries, entry{kind: entryError, text: ev.Error, at: ev.At})
		m.cur = -1

	case core.KindUsage:
		if ev.Usage != nil {
			m.usage.InputTokens += ev.Usage.InputTokens
			m.usage.OutputTokens += ev.Usage.OutputTokens
			if ev.Usage.Model != "" {
				m.usage.Model = ev.Usage.Model
			}
		}

	case core.KindPermission:
		// The dialog is delivered through approvalMsg. The event is still
		// appended to the session log above so a replay can see it.

	case core.KindDone:
		m.cur = -1
	}

	if ev.Kind != core.KindText {
		m.refresh()
	}
}

// flushPending moves buffered text into the open assistant entry.
func (m *Model) flushPending() {
	if m.pendingText == "" {
		return
	}
	if m.cur < 0 || m.cur >= len(m.entries) || m.entries[m.cur].kind != entryAssistant {
		at := m.pendingAt
		if at.IsZero() {
			at = time.Now()
		}
		m.entries = append(m.entries, entry{kind: entryAssistant, at: at})
		m.cur = len(m.entries) - 1
	}
	m.entries[m.cur].text += m.pendingText
	m.pendingText = ""
	m.pendingAt = time.Time{}
	m.refresh()
}

func compactInput(input map[string]any) string {
	if len(input) == 0 {
		return ""
	}
	keys := make([]string, 0, len(input))
	for k := range input {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%v", k, input[k]))
	}
	return strings.Join(parts, " ")
}
