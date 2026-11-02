package harness

import (
	"context"
	"fmt"

	"rig/internal/core"
)

// Stub is an adapter placeholder: it advertises its name and capabilities but
// refuses to run until the real transport is implemented.
type Stub struct {
	AdapterName string
	Caps        Capabilities
	Hint        string
}

func (s Stub) Name() string { return s.AdapterName }

func (s Stub) Capabilities() Capabilities { return s.Caps }

func (s Stub) Run(context.Context, Request, func(core.Event)) error {
	hint := s.Hint
	if hint == "" {
		hint = "not implemented yet"
	}
	return fmt.Errorf("adapter %q is not available: %s", s.AdapterName, hint)
}
