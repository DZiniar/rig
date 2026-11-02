// Command rig is an infrastructure-oriented agent harness for the terminal.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"rig/internal/builtin"
	"rig/internal/config"
	"rig/internal/core"
	"rig/internal/headless"
	"rig/internal/policy"
	"rig/internal/store"
	"rig/internal/tui"
	"rig/internal/version"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "rig:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return runTUI(nil)
	}

	switch args[0] {
	case "-h", "--help", "help":
		usage()
		return nil
	case "-v", "--version", "version":
		fmt.Printf("rig %s\n", version.Version)
		return nil
	case "doctor":
		return runDoctor()
	case "adapters":
		return listAdapters()
	case "init":
		return runInit()
	case "run":
		return runHeadless(args[1:])
	}

	if strings.HasPrefix(args[0], "-") {
		return runTUI(args)
	}
	// `rig <prompt>` is shorthand for the TUI with a first message.
	return runTUI(args)
}

func runTUI(args []string) error {
	fs := flag.NewFlagSet("rig", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.Usage = usage

	adapterFlag := fs.String("adapter", "", "adapter to drive (echo, claude, opencode, native)")
	modelFlag := fs.String("model", "", "model override for the selected adapter")
	modeFlag := fs.String("mode", "", "permission mode: read-only, ask or allow")
	configFlag := fs.String("config", "", "config file (default ~/.config/rig/config.toml)")

	if err := fs.Parse(args); err != nil {
		return err
	}

	cfg, err := loadConfig(*configFlag)
	if err != nil {
		return err
	}
	if err := applyOverrides(&cfg, *adapterFlag, *modelFlag, *modeFlag); err != nil {
		return err
	}

	registry := builtin.Registry()
	adapter, err := registry.MustGet(cfg.Adapter)
	if err != nil {
		return err
	}

	workdir, err := os.Getwd()
	if err != nil {
		return err
	}
	root, err := store.DefaultRoot()
	if err != nil {
		return err
	}

	prompt := strings.TrimSpace(strings.Join(fs.Args(), " "))
	session := core.NewSession(cfg.Adapter, cfg.Model, workdir)

	return tui.Run(context.Background(), tui.Options{
		Config:  cfg,
		Adapter: adapter,
		Session: session,
		Store:   store.Open(root),
		Prompt:  prompt,
		Workdir: workdir,
		Version: version.Version,
	})
}

func runHeadless(args []string) error {
	fs := flag.NewFlagSet("rig run", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	adapterFlag := fs.String("adapter", "", "adapter to drive")
	modelFlag := fs.String("model", "", "model override")
	modeFlag := fs.String("mode", "", "permission mode: read-only, ask or allow")
	configFlag := fs.String("config", "", "config file")
	yesFlag := fs.Bool("yes", false, "auto-approve calls that the policy would ask about")

	if err := fs.Parse(args); err != nil {
		return err
	}

	prompt := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if prompt == "" {
		return fmt.Errorf("usage: rig run [flags] <prompt>")
	}

	cfg, err := loadConfig(*configFlag)
	if err != nil {
		return err
	}
	if err := applyOverrides(&cfg, *adapterFlag, *modelFlag, *modeFlag); err != nil {
		return err
	}

	registry := builtin.Registry()
	adapter, err := registry.MustGet(cfg.Adapter)
	if err != nil {
		return err
	}

	workdir, err := os.Getwd()
	if err != nil {
		return err
	}
	root, err := store.DefaultRoot()
	if err != nil {
		return err
	}

	return headless.Run(context.Background(), headless.Options{
		Config:  cfg,
		Adapter: adapter,
		Session: core.NewSession(cfg.Adapter, cfg.Model, workdir),
		Store:   store.Open(root),
		Prompt:  prompt,
		Yes:     *yesFlag,
		Out:     os.Stdout,
		Err:     os.Stderr,
	})
}

func loadConfig(path string) (config.Config, error) {
	if path != "" {
		abs, err := filepath.Abs(path)
		if err != nil {
			return config.Config{}, err
		}
		if err := os.Setenv("RIG_CONFIG", abs); err != nil {
			return config.Config{}, err
		}
	}
	return config.Load()
}

func applyOverrides(cfg *config.Config, adapter, model, mode string) error {
	if adapter != "" {
		cfg.Adapter = adapter
	}
	if model != "" {
		cfg.Model = model
	}
	if mode != "" {
		parsed, err := policy.ParseMode(mode)
		if err != nil {
			return err
		}
		cfg.Permissions.Mode = string(parsed)
	}
	if _, err := policy.ParseMode(cfg.Permissions.Mode); err != nil {
		return err
	}
	return nil
}

func listAdapters() error {
	registry := builtin.Registry()
	for _, adapter := range registry.All() {
		caps := adapter.Capabilities()
		labels := make([]string, 0, 5)
		if caps.Streaming {
			labels = append(labels, "streaming")
		}
		if caps.Tools {
			labels = append(labels, "tools")
		}
		if caps.Permissions {
			labels = append(labels, "permissions")
		}
		if caps.Resume {
			labels = append(labels, "resume")
		}
		if caps.MCP {
			labels = append(labels, "mcp")
		}
		fmt.Printf("%-10s %s\n", adapter.Name(), strings.Join(labels, " "))
	}
	return nil
}

func runDoctor() error {
	cfgPath, _ := config.Path()
	dataRoot, _ := store.DefaultRoot()

	fmt.Printf("rig %s\n\n", version.Version)
	fmt.Printf("%-10s %s %s/%s\n", "go", runtime.Version(), runtime.GOOS, runtime.GOARCH)
	fmt.Printf("%-10s %s\n", "config", describeConfig(cfgPath))
	fmt.Printf("%-10s %s\n", "sessions", dataRoot)

	adapters := builtin.Registry().Names()
	fmt.Printf("%-10s %s\n", "adapters", strings.Join(adapters, ", "))

	fmt.Println("\nexternal tools")
	for _, name := range []string{
		"claude", "codex", "gemini", "opencode", "pi", "hermes",
		"aws", "terraform", "kubectl", "gcloud", "az", "gh", "git",
	} {
		mark := "✗"
		path, err := exec.LookPath(name)
		if err == nil {
			mark = "✓ " + path
		}
		fmt.Printf("  %-11s %s\n", name, mark)
	}
	return nil
}

func describeConfig(path string) string {
	if _, err := os.Stat(path); err != nil {
		return path + " (missing, defaults in use)"
	}
	return path
}

func runInit() error {
	path, err := config.Path()
	if err != nil {
		return err
	}
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("config already exists at %s", path)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(config.Template()), 0o644); err != nil {
		return err
	}
	fmt.Println("wrote", path)
	return nil
}

func usage() {
	fmt.Fprintf(os.Stderr, `rig — infrastructure agent harness

usage:
  rig [flags] [prompt...]      start the TUI
  rig run [flags] <prompt>     one headless turn
  rig doctor                   environment and tool diagnostics
  rig adapters                 list adapters and capabilities
  rig init                     write a starter config
  rig version                  print the version

flags:
  -adapter <name>   echo | claude | opencode | native
  -model <name>     model override
  -mode <mode>      read-only | ask | allow
  -config <path>    config file
  -yes              (run) auto-approve policy prompts

examples:
  rig
  rig -adapter echo "review the production ECS service"
  rig run -mode read-only "list unhealthy targets"
`)
}
