// Package policy answers one question: may this tool call run?
package policy

import (
	"fmt"
	"path/filepath"
	"strings"

	"rig/internal/core"
)

// Mode is the global posture of a session.
type Mode string

const (
	// ReadOnly allows inspection and blocks anything that changes state.
	ReadOnly Mode = "read-only"
	// Ask allows reads and asks the human before writes.
	Ask Mode = "ask"
	// Allow permits everything not explicitly denied.
	Allow Mode = "allow"
)

func ParseMode(s string) (Mode, error) {
	switch Mode(strings.ToLower(strings.TrimSpace(s))) {
	case ReadOnly:
		return ReadOnly, nil
	case Ask:
		return Ask, nil
	case Allow:
		return Allow, nil
	default:
		return "", fmt.Errorf("unknown permission mode %q (want read-only, ask or allow)", s)
	}
}

// Engine is immutable during a turn; changing the mode builds a new engine.
type Engine struct {
	Mode  Mode
	Allow []string
	Deny  []string
}

// Decision is the outcome of a check.
type Decision struct {
	// Allowed means the call may run without asking.
	Allowed bool
	// RequiresApproval means the UI must ask the human.
	RequiresApproval bool
	// Reason explains a refusal or an approval request.
	Reason string
}

func (d Decision) Permitted() bool {
	return d.Allowed || d.RequiresApproval
}

// Check classifies one tool call.
func (e Engine) Check(tool string, risk core.Risk) Decision {
	if matched(e.Deny, tool) {
		return Decision{Reason: fmt.Sprintf("%s is denied by a policy rule", tool)}
	}
	if matched(e.Allow, tool) {
		return Decision{Allowed: true}
	}

	switch e.Mode {
	case ReadOnly:
		if risk == core.RiskRead {
			return Decision{Allowed: true}
		}
		return Decision{Reason: fmt.Sprintf("%s is %s-risk and the session is read-only", tool, risk)}
	case Ask:
		if risk == core.RiskRead {
			return Decision{Allowed: true}
		}
		return Decision{
			RequiresApproval: true,
			Reason:           fmt.Sprintf("%s is %s-risk", tool, risk),
		}
	case Allow:
		return Decision{Allowed: true}
	default:
		// An unknown mode must fail closed.
		return Decision{Reason: fmt.Sprintf("unknown permission mode %q", e.Mode)}
	}
}

// AutoApprove is the approval function used by headless runs: policies that
// would need a human are treated as a refusal.
func (e Engine) AutoApprove(tool string, risk core.Risk) core.Decision {
	return core.Decision{Approved: e.Check(tool, risk).Allowed}
}

func matched(patterns []string, name string) bool {
	for _, p := range patterns {
		if p == name {
			return true
		}
		if ok, err := filepath.Match(p, name); err == nil && ok {
			return true
		}
	}
	return false
}
