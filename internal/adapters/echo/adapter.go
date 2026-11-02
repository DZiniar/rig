// Package echo is rig's reference adapter.
//
// It runs no model. It emits the same event sequence a real adapter would, so
// the UI, the policy engine, the approval flow and the session log can be
// exercised without an API key or an external binary.
package echo

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"rig/internal/core"
	"rig/internal/harness"
)

type Adapter struct{}

func New() *Adapter { return &Adapter{} }

func (*Adapter) Name() string { return "echo" }

func (*Adapter) Capabilities() harness.Capabilities {
	return harness.Capabilities{Streaming: true, Tools: true, Permissions: true}
}

func (a *Adapter) Run(ctx context.Context, req harness.Request, emit func(core.Event)) error {
	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" {
		return fmt.Errorf("empty prompt")
	}

	emit(core.StatusEvent("thinking"))
	if err := sleep(ctx, 150*time.Millisecond); err != nil {
		return err
	}

	emit(core.ReasoningEvent("No model is attached. The reply is deterministic and exists to exercise the harness."))
	reply := fmt.Sprintf(
		"Received: %s\n\nThis is the echo adapter. It drives the whole path — streaming, tool events, the policy engine, approvals and the session log — without calling a model.\n",
		prompt,
	)
	if err := stream(ctx, emit, reply); err != nil {
		return err
	}

	emit(core.StatusEvent("inspecting identity"))
	identity := core.ToolCall{
		ID:    "call-1",
		Name:  "aws.sts.get-caller-identity",
		Input: map[string]any{"profile": "default", "region": "eu-west-1"},
	}
	if err := runTool(ctx, req, emit, identity, core.RiskRead, func() (bool, string) {
		return true, `{
  "Account": "123456789012",
  "Arn": "arn:aws:iam::123456789012:user/rig-demo",
  "UserId": "AIDARIGDEMOEXAMPLE"
}`
	}); err != nil {
		return err
	}

	if err := stream(ctx, emit, "\nIdentity looks like a demo account. Now a destructive call, to show the approval gate.\n"); err != nil {
		return err
	}

	destroy := core.ToolCall{
		ID:    "call-2",
		Name:  "aws.s3.delete-bucket",
		Input: map[string]any{"bucket": "rig-demo-logs", "force": true},
	}
	if err := runTool(ctx, req, emit, destroy, core.RiskDestructive, func() (bool, string) {
		return true, "bucket rig-demo-logs would be deleted (nothing was touched)"
	}); err != nil {
		return err
	}

	emit(core.UsageEvent(core.Usage{
		Model:        "echo",
		InputTokens:  len(prompt) / 4,
		OutputTokens: len(reply) / 4,
	}))
	emit(core.DoneEvent())
	return nil
}

// runTool applies policy, optionally asks for approval, then emits the call and
// its result. action reports success and the output text.
func runTool(
	ctx context.Context,
	req harness.Request,
	emit func(core.Event),
	call core.ToolCall,
	risk core.Risk,
	action func() (bool, string),
) error {
	decision := req.Policy.Check(call.Name, risk)
	if !decision.Permitted() {
		emit(core.ToolCallEvent(call))
		emit(core.ToolResultEvent(core.ToolResult{
			ID: call.ID, Name: call.Name, OK: false, Output: "blocked: " + decision.Reason,
		}))
		return nil
	}

	emit(core.ToolCallEvent(call))

	if decision.RequiresApproval {
		request := core.PermissionRequest{
			ID:      call.ID,
			Tool:    call.Name,
			Summary: summarize(call),
			Detail:  formatInput(call.Input),
			Risk:    risk,
		}
		emit(core.PermissionEvent(request))
		if req.Approve == nil {
			emit(core.ToolResultEvent(core.ToolResult{
				ID: call.ID, Name: call.Name, OK: false, Output: "no approval handler attached",
			}))
			return nil
		}
		answer, err := req.Approve(ctx, request)
		if err != nil {
			return err
		}
		if !answer.Approved {
			emit(core.ToolResultEvent(core.ToolResult{
				ID: call.ID, Name: call.Name, OK: false, Output: "denied by user",
			}))
			return nil
		}
	}

	started := time.Now()
	ok, output := action()
	emit(core.ToolResultEvent(core.ToolResult{
		ID: call.ID, Name: call.Name, OK: ok, Output: output, Duration: time.Since(started),
	}))
	return nil
}

func stream(ctx context.Context, emit func(core.Event), text string) error {
	const chunk = 12
	runes := []rune(text)
	for start := 0; start < len(runes); start += chunk {
		end := min(start+chunk, len(runes))
		emit(core.TextEvent(string(runes[start:end])))
		if err := sleep(ctx, 18*time.Millisecond); err != nil {
			return err
		}
	}
	return nil
}

func sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func summarize(call core.ToolCall) string {
	parts := []string{strings.ReplaceAll(call.Name, ".", " ")}
	keys := make([]string, 0, len(call.Input))
	for k := range call.Input {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%v", k, call.Input[k]))
	}
	return strings.Join(parts, " ")
}

func formatInput(input map[string]any) string {
	if len(input) == 0 {
		return ""
	}
	keys := make([]string, 0, len(input))
	for k := range input {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&b, "%s: %v\n", k, input[k])
	}
	return strings.TrimRight(b.String(), "\n")
}
