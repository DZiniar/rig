// Package native is rig's own agent loop: it talks to an OpenAI-compatible
// endpoint and runs rig's tools directly, with no external agent in between.
package native

import "rig/internal/harness"

const Name = "native"

func New() harness.Adapter {
	return harness.Stub{
		AdapterName: Name,
		Caps: harness.Capabilities{
			Streaming:   true,
			Tools:       true,
			Permissions: true,
			MCP:         true,
		},
		Hint: "the in-process agent loop is not implemented yet",
	}
}
