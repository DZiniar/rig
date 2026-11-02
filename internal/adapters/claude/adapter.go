// Package claude will drive Claude Code through its streaming JSON interface
// (`claude -p --output-format stream-json --verbose`) instead of scraping the
// TUI.
package claude

import "rig/internal/harness"

const Name = "claude"

func New() harness.Adapter {
	return harness.Stub{
		AdapterName: Name,
		Caps: harness.Capabilities{
			Streaming:   true,
			Tools:       true,
			Permissions: true,
			Resume:      true,
			MCP:         true,
		},
		Hint: "the stream-json transport is not wired yet",
	}
}
