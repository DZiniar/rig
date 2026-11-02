// Package harness defines the seam between rig and the agents it drives.
//
// An adapter owns the transport (subprocess, HTTP, in-process loop), translates
// the agent's output into core.Event values and asks for approval through the
// callback in Request. The UI never imports a concrete adapter.
package harness

import (
	"context"
	"fmt"
	"sort"

	"rig/internal/core"
	"rig/internal/policy"
)

// ApproveFunc blocks until a human or an automatic rule decides.
type ApproveFunc func(ctx context.Context, req core.PermissionRequest) (core.Decision, error)

// Request is one turn sent to an adapter.
type Request struct {
	Prompt       string
	Workdir      string
	Model        string
	SystemPrompt string
	SessionID    string
	Policy       policy.Engine
	Approve      ApproveFunc
}

// Capabilities tells the UI what it can rely on.
type Capabilities struct {
	Streaming   bool
	Tools       bool
	Permissions bool
	Resume      bool
	MCP         bool
}

// Adapter drives one agent implementation.
type Adapter interface {
	Name() string
	Capabilities() Capabilities
	// Run performs one turn. It emits events through emit and returns when the
	// turn ends, the context is cancelled or an error occurs.
	Run(ctx context.Context, req Request, emit func(core.Event)) error
}

// Registry keeps adapters by name.
type Registry struct {
	adapters map[string]Adapter
	order    []string
}

func NewRegistry() *Registry {
	return &Registry{adapters: map[string]Adapter{}}
}

func (r *Registry) Register(a Adapter) {
	name := a.Name()
	if _, exists := r.adapters[name]; !exists {
		r.order = append(r.order, name)
	}
	r.adapters[name] = a
}

func (r *Registry) Get(name string) (Adapter, bool) {
	a, ok := r.adapters[name]
	return a, ok
}

func (r *Registry) MustGet(name string) (Adapter, error) {
	a, ok := r.adapters[name]
	if !ok {
		return nil, fmt.Errorf("unknown adapter %q (available: %v)", name, r.Names())
	}
	return a, nil
}

func (r *Registry) Names() []string {
	out := append([]string(nil), r.order...)
	sort.Strings(out)
	return out
}

func (r *Registry) All() []Adapter {
	out := make([]Adapter, 0, len(r.order))
	for _, name := range r.order {
		out = append(out, r.adapters[name])
	}
	return out
}
