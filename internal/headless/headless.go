// Package headless runs one adapter turn without a terminal UI.
package headless

import (
	"context"
	"fmt"
	"io"
	"strings"

	"rig/internal/config"
	"rig/internal/core"
	"rig/internal/harness"
	"rig/internal/policy"
	"rig/internal/store"
)

type Options struct {
	Config  config.Config
	Adapter harness.Adapter
	Session core.Session
	Store   store.Store
	Prompt  string
	Yes     bool
	Out     io.Writer
	Err     io.Writer
}

// Run streams one turn to the writers and returns the adapter error, if any.
func Run(ctx context.Context, o Options) error {
	mode, err := policy.ParseMode(o.Config.Permissions.Mode)
	if err != nil {
		return err
	}
	engine := policy.Engine{
		Mode:  mode,
		Allow: o.Config.Permissions.Allow,
		Deny:  o.Config.Permissions.Deny,
	}

	approve := func(ctx context.Context, req core.PermissionRequest) (core.Decision, error) {
		if o.Yes {
			fmt.Fprintf(o.Err, "auto-approved %s (%s)\n", req.Tool, req.Risk)
			return core.Decision{Approved: true}, nil
		}
		fmt.Fprintf(o.Err, "denied %s: %s — use --yes to auto-approve\n", req.Tool, req.Summary)
		return core.Decision{Approved: false}, nil
	}

	log, err := o.Store.Create(o.Session)
	if err != nil {
		return err
	}
	defer log.Close()

	req := harness.Request{
		Prompt:       o.Prompt,
		Workdir:      o.Session.Workdir,
		Model:        o.Config.Model,
		SystemPrompt: o.Config.System,
		SessionID:    o.Session.ID,
		Policy:       engine,
		Approve:      approve,
	}

	runErr := o.Adapter.Run(ctx, req, func(ev core.Event) {
		_ = log.Append(ev)
		switch ev.Kind {
		case core.KindText:
			fmt.Fprint(o.Out, ev.Text)
		case core.KindReasoning:
			fmt.Fprintf(o.Err, "· %s\n", strings.TrimSpace(ev.Text))
		case core.KindStatus:
			fmt.Fprintf(o.Err, "· %s\n", ev.Status)
		case core.KindToolCall:
			if ev.Tool != nil {
				fmt.Fprintf(o.Err, "⚙ %s\n", ev.Tool.Name)
			}
		case core.KindToolResult:
			if ev.Result != nil {
				mark := "✓"
				if !ev.Result.OK {
					mark = "✗"
				}
				fmt.Fprintf(o.Err, "%s %s\n", mark, firstLine(ev.Result.Output))
			}
		case core.KindUsage:
			if ev.Usage != nil {
				fmt.Fprintf(o.Err, "· tokens %d in / %d out\n", ev.Usage.InputTokens, ev.Usage.OutputTokens)
			}
		case core.KindError:
			fmt.Fprintf(o.Err, "! %s\n", ev.Error)
		}
	})

	if runErr != nil {
		return runErr
	}
	fmt.Fprintln(o.Out)
	return nil
}

func firstLine(s string) string {
	line := strings.Join(strings.Fields(s), " ")
	if len(line) > 120 {
		line = line[:117] + "…"
	}
	return line
}
