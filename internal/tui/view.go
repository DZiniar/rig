package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func (m *Model) View() string {
	if m.quitting {
		return ""
	}
	if !m.ready {
		return m.styles.dim.Render("rig · starting…")
	}

	header := m.renderHeader()
	composer := m.renderComposer()
	footer := m.renderFooter()

	width := max(24, m.width)
	bodyWidth := width - 2
	bodyHeight := m.height - lipgloss.Height(header) - lipgloss.Height(composer) - lipgloss.Height(footer)
	if bodyHeight < 1 {
		bodyHeight = 1
	}
	if m.viewport.Width != bodyWidth || m.viewport.Height != bodyHeight {
		m.viewport.Width = bodyWidth
		m.viewport.Height = bodyHeight
		m.refresh()
	}

	body := lipgloss.NewStyle().Padding(0, 1).Render(m.viewport.View())
	return lipgloss.JoinVertical(lipgloss.Left, header, body, composer, footer)
}

func (m *Model) refresh() {
	if !m.ready {
		return
	}
	follow := m.viewport.AtBottom() || m.running
	m.viewport.SetContent(m.renderEntries())
	if follow {
		m.viewport.GotoBottom()
	}
}

func (m *Model) renderHeader() string {
	left := m.styles.accent.Render("rig") + " " + m.styles.dim.Render(m.version)
	model := m.cfg.Model
	if model == "" {
		model = "auto"
	}
	right := m.styles.dim.Render(fmt.Sprintf("%s · %s · %s · %s",
		m.adapter.Name(), model, m.cfg.Permissions.Mode, m.session.ShortID()))
	line := left + "  " + right
	return ansi.Truncate(line, max(10, m.width), "…")
}

func (m *Model) renderFooter() string {
	var left string
	switch {
	case m.err != nil:
		left = m.styles.errorText.Render(m.err.Error())
	case m.running:
		status := m.status
		if status == "" {
			status = "working"
		}
		left = m.spinner.View() + " " + m.styles.dim.Render(status)
	default:
		left = m.styles.dim.Render("enter send · ctrl+j newline · /help · ctrl+c quit")
	}

	right := ""
	if m.usage.InputTokens > 0 || m.usage.OutputTokens > 0 {
		right = m.styles.dim.Render(fmt.Sprintf("%d in · %d out", m.usage.InputTokens, m.usage.OutputTokens))
	}

	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	return ansi.Truncate(left+strings.Repeat(" ", gap)+right, max(10, m.width), "…")
}

func (m *Model) renderComposer() string {
	contentWidth := max(16, m.width-6)
	m.input.SetWidth(contentWidth)

	if m.approval != nil {
		return m.styles.boxAlert.Width(contentWidth).Render(m.renderApproval(contentWidth))
	}
	return m.styles.box.Width(contentWidth).Render(m.input.View())
}

func (m *Model) renderApproval(width int) string {
	a := m.approval.req
	lines := []string{
		m.styles.fail.Bold(true).Render("⚠ approval required"),
		"",
		m.styles.dim.Render("tool   ") + a.Tool,
		m.styles.dim.Render("risk   ") + string(a.Risk),
		m.styles.dim.Render("call   ") + a.Summary,
	}
	if a.Detail != "" {
		lines = append(lines, m.styles.dim.Render("detail ")+strings.Join(strings.Split(a.Detail, "\n"), ", "))
	}
	lines = append(lines, "",
		m.styles.ok.Render("[y] approve")+"   "+
			m.styles.accent.Render("[a] always")+"   "+
			m.styles.fail.Render("[n] deny"),
	)
	return wrap(strings.Join(lines, "\n"), width)
}

func (m *Model) renderEntries() string {
	width := max(20, m.viewport.Width)
	if len(m.entries) == 0 {
		return m.welcome(width)
	}

	var b strings.Builder
	for i, e := range m.entries {
		if i > 0 {
			b.WriteString("\n")
		}
		switch e.kind {
		case entryUser:
			fmt.Fprintf(&b, "%s\n%s\n", m.styles.user.Render("you"), wrap(e.text, width))
		case entryAssistant:
			fmt.Fprintf(&b, "%s\n%s\n", m.styles.assistant.Render("rig"), wrap(e.text, width))
		case entryReasoning:
			fmt.Fprintf(&b, "%s\n", m.styles.note.Render(wrap("thinking · "+e.text, width)))
		case entryToolCall:
			fmt.Fprintf(&b, "%s\n", m.styles.tool.Render(wrap("⚙ "+e.text, width)))
		case entryToolResult:
			mark := m.styles.ok.Render("✓")
			if !e.ok {
				mark = m.styles.fail.Render("✗")
			}
			body := e.text
			if strings.TrimSpace(body) == "" {
				body = "(no output)"
			}
			body = indent(limitLines(body, 12))
			fmt.Fprintf(&b, "%s %s\n", mark, m.styles.dim.Render(wrap(body, width-2)))
		case entryError:
			fmt.Fprintf(&b, "%s\n", m.styles.errorText.Render(wrap("! "+e.text, width)))
		case entryNote:
			fmt.Fprintf(&b, "%s\n", m.styles.note.Render(wrap("· "+e.text, width)))
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

func (m *Model) welcome(width int) string {
	mode := m.cfg.Permissions.Mode
	lines := []string{
		m.styles.accent.Render("rig") + " " + m.styles.dim.Render(m.version),
		"",
		m.styles.title.Render("Infrastructure harness for the terminal."),
		"",
		m.styles.dim.Render("adapter   ") + m.adapter.Name(),
		m.styles.dim.Render("mode      ") + mode,
		m.styles.dim.Render("workdir   ") + m.workdir,
		"",
		m.styles.dim.Render("Type a request. /help lists commands; ctrl+c quits."),
	}
	return wrap(strings.Join(lines, "\n"), width)
}

func wrap(s string, width int) string {
	if width < 10 {
		width = 10
	}
	rendered := lipgloss.NewStyle().Width(width).Render(s)
	lines := strings.Split(rendered, "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " ")
	}
	return strings.Join(lines, "\n")
}

func indent(s string) string {
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = "  " + lines[i]
	}
	return strings.Join(lines, "\n")
}

func limitLines(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) <= n {
		return strings.Join(lines, "\n")
	}
	return strings.Join(lines[:n], "\n") + fmt.Sprintf("\n… %d more lines", len(lines)-n)
}
