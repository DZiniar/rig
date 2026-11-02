// Package builtin wires every known adapter into one registry.
package builtin

import (
	"rig/internal/adapters/claude"
	"rig/internal/adapters/echo"
	"rig/internal/adapters/native"
	"rig/internal/adapters/opencode"
	"rig/internal/harness"
)

// Registry returns the adapters shipped with this build.
func Registry() *harness.Registry {
	r := harness.NewRegistry()
	r.Register(echo.New())
	r.Register(claude.New())
	r.Register(opencode.New())
	r.Register(native.New())
	return r
}
