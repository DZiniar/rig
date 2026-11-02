package tui

import (
	"strings"
	"testing"

	"rig/internal/core"
)

func TestStreamedTextIsBufferedUntilFlush(t *testing.T) {
	m := sized(80, 24)
	m.running = true

	m.handleEvent(core.TextEvent("hello "))
	m.handleEvent(core.TextEvent("world"))
	if len(m.entries) != 0 {
		t.Fatalf("entries = %d, want text to stay buffered before a tick", len(m.entries))
	}

	m.flushPending()
	if len(m.entries) != 1 || m.entries[0].kind != entryAssistant {
		t.Fatalf("entries = %+v, want one assistant entry", m.entries)
	}
	if got := m.entries[0].text; got != "hello world" {
		t.Fatalf("assistant text = %q, want %q", got, "hello world")
	}
}

func TestNonTextEventFlushesPendingTextInOrder(t *testing.T) {
	m := sized(80, 24)
	m.running = true

	m.handleEvent(core.TextEvent("checking"))
	m.handleEvent(core.ToolCallEvent(core.ToolCall{Name: "aws.sts.get-caller-identity"}))

	if m.pendingText != "" {
		t.Fatalf("pending text = %q, want it flushed by the tool call", m.pendingText)
	}
	if len(m.entries) != 2 {
		t.Fatalf("entries = %d, want assistant then tool call", len(m.entries))
	}
	if m.entries[0].kind != entryAssistant || m.entries[1].kind != entryToolCall {
		t.Fatalf("entry kinds = %v, %v", m.entries[0].kind, m.entries[1].kind)
	}
}

func TestFinishRunFlushesRemainingText(t *testing.T) {
	m := sized(80, 24)
	m.running = true
	m.handleEvent(core.TextEvent("tail"))
	m.finishRun(nil)

	if m.pendingText != "" {
		t.Fatalf("pending text = %q after finish", m.pendingText)
	}
	if len(m.entries) == 0 || !strings.Contains(m.entries[len(m.entries)-1].text, "tail") {
		t.Fatalf("entries = %+v, want the tail appended", m.entries)
	}
}

func TestToolCallFallsBackToTextWhenNameIsMissing(t *testing.T) {
	m := sized(40, 24)
	m.entries = append(m.entries, entry{kind: entryToolCall, text: "aws s3 ls"})
	m.refresh()

	view := m.View()
	if !strings.Contains(view, "⚙ aws s3 ls") {
		t.Fatalf("tool call headline missing:\n%s", view)
	}
	if strings.Contains(view, "⚙ \n") {
		t.Fatalf("empty tool headline kept:\n%s", view)
	}
}
