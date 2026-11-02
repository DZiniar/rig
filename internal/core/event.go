// Package core defines the language every adapter and every client speaks:
// the event stream, tool calls, permission requests and token usage.
//
// Nothing in this package knows about a concrete agent, a terminal or a file
// system. Adapters translate their own protocol into these values, the TUI and
// the headless runner consume them.
package core

import "time"

// Kind is the discriminator of an Event.
type Kind string

const (
	KindStatus     Kind = "status"
	KindText       Kind = "text"
	KindReasoning  Kind = "reasoning"
	KindToolCall   Kind = "tool_call"
	KindToolResult Kind = "tool_result"
	KindPermission Kind = "permission"
	KindUsage      Kind = "usage"
	KindError      Kind = "error"
	KindDone       Kind = "done"
)

// Risk describes how dangerous a tool invocation is. Adapters classify their
// own tools; the policy engine decides what to do with that classification.
type Risk string

const (
	RiskRead        Risk = "read"
	RiskWrite       Risk = "write"
	RiskDestructive Risk = "destructive"
)

// ToolCall is a request from the model to run a tool.
type ToolCall struct {
	ID    string         `json:"id,omitempty"`
	Name  string         `json:"name"`
	Input map[string]any `json:"input,omitempty"`
}

// ToolResult is the outcome of a ToolCall.
type ToolResult struct {
	ID       string        `json:"id,omitempty"`
	Name     string        `json:"name,omitempty"`
	OK       bool          `json:"ok"`
	Output   string        `json:"output,omitempty"`
	Duration time.Duration `json:"duration,omitempty"`
}

// Usage reports token consumption for a turn.
type Usage struct {
	Model        string `json:"model,omitempty"`
	InputTokens  int    `json:"input_tokens"`
	OutputTokens int    `json:"output_tokens"`
}

// PermissionRequest asks the human (or an automatic policy) to approve a tool
// call before the adapter executes it.
type PermissionRequest struct {
	ID      string `json:"id,omitempty"`
	Tool    string `json:"tool"`
	Summary string `json:"summary"`
	Detail  string `json:"detail,omitempty"`
	Risk    Risk   `json:"risk"`
}

// Decision is the answer to a PermissionRequest.
type Decision struct {
	Approved bool
	Remember bool
}

// Event is the single message type of the harness.
type Event struct {
	Kind       Kind               `json:"kind"`
	At         time.Time          `json:"at"`
	Text       string             `json:"text,omitempty"`
	Status     string             `json:"status,omitempty"`
	Tool       *ToolCall          `json:"tool,omitempty"`
	Result     *ToolResult        `json:"result,omitempty"`
	Usage      *Usage             `json:"usage,omitempty"`
	Permission *PermissionRequest `json:"permission,omitempty"`
	Error      string             `json:"error,omitempty"`
}

// NewEvent stamps an event with the current time.
func NewEvent(kind Kind) Event {
	return Event{Kind: kind, At: time.Now().UTC()}
}

func StatusEvent(status string) Event {
	ev := NewEvent(KindStatus)
	ev.Status = status
	return ev
}

func TextEvent(text string) Event {
	ev := NewEvent(KindText)
	ev.Text = text
	return ev
}

func ReasoningEvent(text string) Event {
	ev := NewEvent(KindReasoning)
	ev.Text = text
	return ev
}

func ToolCallEvent(call ToolCall) Event {
	ev := NewEvent(KindToolCall)
	ev.Tool = &call
	return ev
}

func ToolResultEvent(result ToolResult) Event {
	ev := NewEvent(KindToolResult)
	ev.Result = &result
	return ev
}

func UsageEvent(usage Usage) Event {
	ev := NewEvent(KindUsage)
	ev.Usage = &usage
	return ev
}

func PermissionEvent(request PermissionRequest) Event {
	ev := NewEvent(KindPermission)
	ev.Permission = &request
	return ev
}

func ErrorEvent(err error) Event {
	ev := NewEvent(KindError)
	if err != nil {
		ev.Error = err.Error()
	}
	return ev
}

func DoneEvent() Event {
	return NewEvent(KindDone)
}
