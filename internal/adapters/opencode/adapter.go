// Package opencode will drive OpenCode over its server/ACP interface.
package opencode

import "rig/internal/harness"

const Name = "opencode"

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
		Hint: "the OpenCode client is not wired yet",
	}
}
