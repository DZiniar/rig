package tui

import (
	"context"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"rig/internal/config"
	"rig/internal/core"
	"rig/internal/harness"
)

type stubAdapter struct{}

func (stubAdapter) Name() string                       { return "stub" }
func (stubAdapter) Capabilities() harness.Capabilities { return harness.Capabilities{} }
func (stubAdapter) Run(context.Context, harness.Request, func(core.Event)) error {
	return nil
}

func testModel() *Model {
	return newModel(Options{
		Config:  config.Default(),
		Adapter: stubAdapter{},
		Session: core.NewSession("echo", "", "/tmp"),
		Version: "test",
		Workdir: "/tmp",
	})
}

// sized builds a model the same way the program does after a WindowSizeMsg.
func sized(width, height int) *Model {
	m := testModel()
	m.width, m.height = width, height
	m.ready = true
	m.relayout()
	return m
}

func checkFrame(t *testing.T, m *Model, width, height int) string {
	t.Helper()
	view := m.View()
	lines := strings.Split(view, "\n")
	if got := len(lines); got != height {
		t.Errorf("%dx%d: frame height = %d, want %d\n%s", width, height, got, height, view)
	}
	for i, line := range lines {
		if got := ansi.StringWidth(line); got > width {
			t.Errorf("%dx%d: line %d width = %d > %d: %q", width, height, i, got, width, line)
		}
	}
	return view
}

func TestViewFillsTerminal(t *testing.T) {
	for _, size := range [][2]int{{120, 40}, {80, 24}, {60, 18}, {40, 12}, {24, 10}} {
		m := sized(size[0], size[1])
		m.entries = append(m.entries,
			entry{kind: entryUser, text: "Check the bucket policy for prod and tell me whether public access is blocked anywhere."},
			entry{kind: entryAssistant, text: "Looking at prod-assets, the policy allows s3:GetObject to *. That is a finding.\n\nNext I will list the ACLs."},
			entry{kind: entryToolCall, name: "aws.s3api.get-bucket-acl", text: "bucket=prod-assets"},
			entry{kind: entryToolResult, name: "aws.s3api.get-bucket-acl", text: "{\n  \"Owner\": \"arn:aws:iam::123456789012:root\",\n  \"Grants\": []\n}", ok: true},
			entry{kind: entryNote, text: "permission mode is now ask"},
		)
		m.refresh()
		checkFrame(t, m, size[0], size[1])
	}
}

func TestViewNeverExceedsWidthWithLongTokens(t *testing.T) {
	long := "https://example.com/" + strings.Repeat("segment/", 40)
	for _, width := range []int{120, 80, 40, 24} {
		m := sized(width, 24)
		m.entries = append(m.entries,
			entry{kind: entryAssistant, text: "See " + long},
			entry{kind: entryToolCall, name: "aws." + strings.Repeat("very-long-tool-name.", 4), text: "key=" + strings.Repeat("v", 120)},
			entry{kind: entryToolResult, name: "aws.s3.head-object", text: strings.Repeat("x", 300), ok: false},
			entry{kind: entryReasoning, text: strings.Repeat("reasoning ", 40)},
			entry{kind: entryError, text: strings.Repeat("boom ", 60)},
		)
		m.refresh()
		checkFrame(t, m, width, 24)
	}
}

func TestViewWithApproval(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {40, 12}, {24, 10}} {
		m := sized(size[0], size[1])
		m.approval = &approvalState{
			req: core.PermissionRequest{
				Tool:    "aws.s3.delete-bucket",
				Summary: "aws s3 delete-bucket bucket=prod-logs",
				Detail:  "force=true",
				Risk:    core.RiskDestructive,
			},
			reply: make(chan core.Decision, 1),
		}
		m.relayout()
		view := checkFrame(t, m, size[0], size[1])
		if !strings.Contains(view, "approval required") {
			t.Errorf("%dx%d: approval title missing\n%s", size[0], size[1], view)
		}
		if !strings.Contains(view, "[n]") {
			t.Errorf("%dx%d: deny action missing\n%s", size[0], size[1], view)
		}
	}
}

func TestComposerGrowsWithInput(t *testing.T) {
	m := sized(80, 24)
	m.input.SetValue("first line\nsecond line\nthird line")
	m.relayout()
	if m.composerLines < 3 {
		t.Fatalf("composer lines = %d, want at least 3", m.composerLines)
	}
	checkFrame(t, m, 80, 24)
}

func TestComposerKeepsLongInputInsideBorder(t *testing.T) {
	m := sized(24, 24)
	m.input.SetValue(strings.Repeat("word ", 40))
	m.relayout()
	if m.composerLines != 6 {
		t.Errorf("composer lines = %d, want the 6-line cap", m.composerLines)
	}
	checkFrame(t, m, 24, 24)
}

func TestStreamingCaretBlinks(t *testing.T) {
	m := sized(80, 24)
	m.running = true
	m.entries = append(m.entries, entry{kind: entryAssistant, text: "streaming"})
	m.cur = 0
	m.frame = 0
	m.refresh()
	if !strings.Contains(m.View(), "▌") {
		t.Fatal("caret should be visible on the first frame")
	}
	m.frame = 8
	m.refresh()
	if strings.Contains(m.View(), "▌") {
		t.Fatal("caret should be hidden on the eighth frame")
	}
}

func TestWelcomeFitsSmallTerminal(t *testing.T) {
	m := sized(24, 10)
	checkFrame(t, m, 24, 10)
	if !strings.Contains(m.View(), "harness") {
		t.Error("compact welcome should keep the product line")
	}
}

func TestHeaderDropsFieldsBeforeMode(t *testing.T) {
	m := sized(28, 24)
	header := m.renderHeader(m.width)
	if got := lipgloss.Width(header); got > m.width {
		t.Fatalf("header width = %d > %d: %q", got, m.width, header)
	}
	if !strings.Contains(header, "ask") {
		t.Errorf("permission mode should survive a narrow header: %q", header)
	}
}
