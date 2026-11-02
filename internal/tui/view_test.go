package tui

import (
	"context"
	"testing"

	"github.com/charmbracelet/lipgloss"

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
	input := newModel(Options{
		Config:  config.Default(),
		Session: core.NewSession("echo", "", "/tmp"),
		Version: "test",
		Workdir: "/tmp",
	})
	return input
}

func TestViewFillsTerminalHeight(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {120, 40}, {60, 18}} {
		m := testModel()
		m.width, m.height = size[0], size[1]
		m.ready = true
		m.adapter = stubAdapter{}
		m.entries = append(m.entries, entry{kind: entryUser, text: "hello"})
		m.entries = append(m.entries, entry{kind: entryAssistant, text: "world"})

		view := m.View()
		if got := lipgloss.Height(view); got != size[1] {
			t.Errorf("%dx%d: view height = %d, want %d", size[0], size[1], got, size[1])
		}
	}
}

func TestViewWithApproval(t *testing.T) {
	m := testModel()
	m.width, m.height = 80, 24
	m.ready = true
	m.adapter = stubAdapter{}
	m.approval = &approvalState{
		req: core.PermissionRequest{
			Tool:    "aws.s3.delete-bucket",
			Summary: "aws s3 delete-bucket bucket=prod",
			Risk:    core.RiskDestructive,
		},
		reply: make(chan core.Decision, 1),
	}

	view := m.View()
	if got := lipgloss.Height(view); got != 24 {
		t.Errorf("view height = %d, want 24", got)
	}
}
