package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const (
	minTermWidth    = 24
	maxContentWidth = 100
	maxComposerRows = 6
)

// View renders the whole frame. It is pure: all sizes were computed in
// relayout, so rendering never changes the model.
func (m *Model) View() string {
	if m.quitting {
		return ""
	}
	if !m.ready {
		return m.styles.dim.Render("rig · starting…")
	}

	width := max(minTermWidth, m.width)
	header := m.renderHeader(width)

	parts := []string{header}
	if m.showRule {
		parts = append(parts, m.renderRule(width))
	}
	parts = append(parts,
		lipgloss.NewStyle().Padding(0, 1).Render(m.viewport.View()),
		m.renderComposer(),
		m.renderFooter(width),
	)
	return fitLines(lipgloss.JoinVertical(lipgloss.Left, parts...), width)
}

// relayout recomputes every region size. Called after each message instead of
// from View, which keeps a resize from producing one frame of broken layout.
func (m *Model) relayout() {
	if !m.ready {
		return
	}
	width := max(minTermWidth, m.width)
	height := m.height

	// One content column for transcript and composer, capped for readability.
	m.contentWidth = min(max(16, width-2), maxContentWidth)
	m.composerInner = max(8, m.contentWidth-2)
	m.showRule = width >= 40 && height >= 14

	lines := m.composerHeight()
	const headerRows, footerRows = 1, 1
	ruleRows := 0
	if m.showRule {
		ruleRows = 1
	}
	// Keep at least one transcript line: shrink the composer before the body.
	if limit := height - headerRows - ruleRows - footerRows - 2 - 1; lines > limit {
		lines = max(1, limit)
	}
	m.composerLines = lines

	if m.approval == nil {
		m.input.SetWidth(m.composerInner)
		m.input.SetHeight(lines)
	}

	body := height - headerRows - ruleRows - 2 - lines - footerRows
	if body < 1 {
		body = 1
	}
	if m.viewport.Width != m.contentWidth || m.viewport.Height != body {
		m.viewport.Width = m.contentWidth
		m.viewport.Height = body
		m.refresh()
	}
}

// composerHeight is the number of text rows inside the composer border.
func (m *Model) composerHeight() int {
	if m.approval != nil {
		body := m.renderApproval(m.composerInner)
		return clamp(lipgloss.Height(body), 1, 10)
	}
	value := m.input.Value()
	if value == "" {
		return 1
	}
	// The textarea shows a two-column prompt, so text wraps two columns early.
	wrapped := ansi.Wordwrap(value, max(4, m.composerInner-2), "")
	return clamp(lipgloss.Height(wrapped), 1, maxComposerRows)
}

func (m *Model) refresh() {
	if !m.ready {
		return
	}
	// The welcome screen starts at the top; a transcript follows new output
	// only when the reader is already at the bottom.
	follow := m.viewport.AtBottom()
	if len(m.entries) == 0 {
		follow = false
	}
	m.viewport.SetContent(m.renderEntries())
	if follow {
		m.viewport.GotoBottom()
	}
}

func (m *Model) renderHeader(width int) string {
	left := m.styles.accent.Render("rig")
	if m.version != "" {
		left += " " + m.styles.dim.Render(m.version)
	}
	leftWidth := lipgloss.Width(left)

	mode := m.cfg.Permissions.Mode
	if mode == "" {
		mode = "ask"
	}
	model := m.cfg.Model
	if model == "" {
		model = "auto"
	}

	// Most useful pieces survive the longest when the terminal narrows.
	fields := []string{m.adapter.Name(), model, mode, m.session.ShortID()}
	for _, i := range []int{3, 1, 0} {
		if leftWidth+2+metaWidth(fields) <= width {
			break
		}
		fields[i] = ""
	}
	right := m.renderMeta(fields)
	if right == "" {
		return ansi.Truncate(left, width, "…")
	}
	gap := width - leftWidth - lipgloss.Width(right)
	if gap < 2 {
		return ansi.Truncate(left+"  "+right, width, "…")
	}
	return left + strings.Repeat(" ", gap) + right
}

func metaWidth(fields []string) int {
	w := 0
	for _, f := range fields {
		if f != "" {
			w += lipgloss.Width(f)
		}
	}
	nonEmpty := 0
	for _, f := range fields {
		if f != "" {
			nonEmpty++
		}
	}
	if nonEmpty > 1 {
		w += 3 * (nonEmpty - 1)
	}
	return w
}

func (m *Model) renderMeta(fields []string) string {
	var parts []string
	for i, f := range fields {
		if f == "" {
			continue
		}
		// Index 2 is always the permission mode, even after optional fields
		// were dropped from the list.
		if i == 2 {
			parts = append(parts, m.modeStyle(f).Render(f))
			continue
		}
		parts = append(parts, m.styles.dim.Render(f))
	}
	return strings.Join(parts, m.styles.dim.Render(" · "))
}

func (m *Model) modeStyle(mode string) lipgloss.Style {
	switch mode {
	case "read-only":
		return m.styles.modeRO
	case "allow":
		return m.styles.modeAllow
	default:
		return m.styles.modeAsk
	}
}

func (m *Model) renderRule(width int) string {
	return m.styles.rule.Render(strings.Repeat("─", width))
}

func (m *Model) renderFooter(width int) string {
	var left string
	switch {
	case m.err != nil:
		left = m.styles.errorText.Render("! " + m.err.Error())
	case m.approval != nil:
		left = m.styles.modeAllow.Render("approval pending")
	case m.running:
		status := m.status
		if status == "" {
			status = "working"
		}
		left = m.spinner.View() + " " + m.styles.dim.Render(status)
		if d := time.Since(m.startedAt); d >= time.Second {
			left += " " + m.styles.dim.Render(d.Round(time.Second).String())
		}
	default:
		left = m.styles.dim.Render(m.hint(width))
	}

	right := ""
	if m.usage.InputTokens > 0 || m.usage.OutputTokens > 0 {
		right = m.styles.dim.Render(fmt.Sprintf("%d in · %d out", m.usage.InputTokens, m.usage.OutputTokens))
	}

	gap := width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		right = ""
		gap = width - lipgloss.Width(left)
	}
	if gap < 1 {
		return ansi.Truncate(left, width, "…")
	}
	return left + strings.Repeat(" ", gap) + right
}

func (m *Model) hint(width int) string {
	switch {
	case width >= 78:
		return "enter send · ctrl+j newline · /help · ctrl+c quit"
	case width >= 54:
		return "enter send · /help · ctrl+c quit"
	case width >= 36:
		return "/help · ctrl+c quit"
	default:
		return "ctrl+c quit"
	}
}

func (m *Model) renderComposer() string {
	inner := m.composerInner
	// Lip Gloss Width includes horizontal padding, so add it back explicitly:
	// width = inner content + 2 padding + 2 border.
	if m.approval != nil {
		body := fitHeight(m.renderApproval(inner), m.composerLines)
		return m.styles.boxAlert.Width(inner + 2).Render(body)
	}
	return m.styles.box.Width(inner + 2).Render(m.input.View())
}

func (m *Model) renderApproval(width int) string {
	a := m.approval.req

	title := "⚠ approval required"
	if a.Risk != "" {
		title += " · " + string(a.Risk)
	}
	summary := a.Summary
	if a.Detail != "" {
		summary += "  " + a.Detail
	}
	actions := "[y] approve  [a] always  [n] deny"
	if width < 34 {
		actions = "[y] yes  [n] no"
	}

	return strings.Join([]string{
		m.styles.fail.Bold(true).Render(wrapText(title, max(10, width))),
		m.styles.title.Render(wrapText(a.Tool, max(10, width))),
		m.styles.accent.Render(wrapText(actions, max(10, width))),
		m.styles.dim.Render(wrapText(summary, max(10, width))),
	}, "\n")
}

func (m *Model) renderEntries() string {
	width := max(12, m.contentWidth)
	if len(m.entries) == 0 {
		return m.welcome(width)
	}

	blocks := make([]string, 0, len(m.entries))
	for i, e := range m.entries {
		switch e.kind {
		case entryUser:
			blocks = append(blocks, m.styles.user.Render("you")+"\n"+wrapText(e.text, width))
		case entryAssistant:
			text := e.text
			if i == m.cur && m.running && m.caretVisible() {
				text = strings.TrimRight(text, "\n") + "▌"
			}
			blocks = append(blocks, m.styles.assistant.Render("rig")+"\n"+wrapText(text, width))
		case entryReasoning:
			blocks = append(blocks, m.renderPrefixed("· thinking", e.text, width, m.styles.note))
		case entryToolCall:
			blocks = append(blocks, m.renderToolCall(e, width))
		case entryToolResult:
			blocks = append(blocks, m.renderToolResult(e, width))
		case entryError:
			blocks = append(blocks, m.renderPrefixed("✗", e.text, width, m.styles.errorText))
		case entryNote:
			blocks = append(blocks, m.renderPrefixed("·", e.text, width, m.styles.note))
		}
	}
	return strings.Join(blocks, "\n\n")
}

// renderPrefixed puts a label on the first line and indents continuation lines
// under it, so wrapped text keeps a visible left edge.
func (m *Model) renderPrefixed(prefix string, text string, width int, style lipgloss.Style) string {
	body := wrapText(text, max(10, width-lipgloss.Width(prefix)-1))
	lines := strings.Split(body, "\n")
	for i := range lines {
		if i == 0 {
			lines[i] = style.Render(prefix + " " + lines[i])
		} else {
			lines[i] = style.Render(strings.Repeat(" ", lipgloss.Width(prefix)+1) + lines[i])
		}
	}
	return strings.Join(lines, "\n")
}

func (m *Model) renderToolCall(e entry, width int) string {
	name := strings.ReplaceAll(e.name, ".", " ")
	detail := e.text
	if strings.TrimSpace(name) == "" {
		name, detail = strings.ReplaceAll(detail, ".", " "), ""
	}
	head := m.styles.tool.Render(wrapText("⚙ "+name, max(10, width)))
	if strings.TrimSpace(detail) == "" {
		return head
	}
	body := wrapText(detail, max(10, width-4))
	lines := strings.Split(body, "\n")
	for i := range lines {
		lines[i] = m.styles.dim.Render("  " + lines[i])
	}
	return head + "\n" + strings.Join(lines, "\n")
}

func (m *Model) renderToolResult(e entry, width int) string {
	mark := m.styles.ok.Render("✓")
	if !e.ok {
		mark = m.styles.fail.Render("✗")
	}
	head := mark
	if e.name != "" {
		head += " " + m.styles.dim.Render(strings.ReplaceAll(e.name, ".", " "))
	}

	body := e.text
	if strings.TrimSpace(body) == "" {
		body = "(no output)"
	}
	body = limitLines(body, 12)
	wrapped := wrapText(body, max(10, width-4))
	lines := strings.Split(wrapped, "\n")
	for i := range lines {
		lines[i] = "  " + m.styles.dim.Render("│ ") + m.styles.dim.Render(lines[i])
	}
	return head + "\n" + strings.Join(lines, "\n")
}

func (m *Model) caretVisible() bool {
	return (m.frame/8)%2 == 0
}

func (m *Model) welcome(width int) string {
	mode := m.cfg.Permissions.Mode
	if mode == "" {
		mode = "ask"
	}
	title := m.styles.title.Render(wrapText("Infrastructure harness for the terminal.", width))
	hint := m.styles.dim.Render(wrapText("Type a request. /help lists commands; ctrl+c quits.", width))

	// The header already carries adapter, model, mode and session; on a short
	// terminal the welcome screen does not need to repeat them.
	if m.viewport.Height < 12 {
		return title + "\n\n" + hint
	}
	lines := []string{
		title,
		"",
		m.styles.dim.Render("adapter   ") + wrapText(m.adapter.Name(), max(10, width-10)),
		m.styles.dim.Render("mode      ") + m.modeStyle(mode).Render(mode),
		m.styles.dim.Render("workdir   ") + wrapText(m.workdir, max(10, width-10)),
		"",
		hint,
	}
	return strings.Join(lines, "\n")
}

// wrapText word-wraps and then hard-wraps, so URLs, JSON and long tokens can
// never push a line past the terminal width.
func wrapText(s string, width int) string {
	if width < 1 {
		width = 1
	}
	s = ansi.Wordwrap(s, width, "")
	s = ansi.Hardwrap(s, width, true)
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " ")
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

func limitLines(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) <= n {
		return strings.Join(lines, "\n")
	}
	return strings.Join(lines[:n], "\n") + fmt.Sprintf("\n… %d more lines", len(lines)-n)
}

// fitLines is the final guard: no rendered line may exceed the terminal, or
// the terminal wraps it and the frame grows a ghost row.
func fitLines(s string, width int) string {
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = ansi.Truncate(lines[i], width, "")
	}
	return strings.Join(lines, "\n")
}

func fitHeight(s string, n int) string {
	lines := strings.Split(s, "\n")
	if len(lines) > n {
		lines = lines[:n]
	}
	for len(lines) < n {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
