package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/visual-coordinator/cli/internal/application/coordinator"
)

type Config struct {
	Server  string
	AgentID string
	Output  string
}

func DefaultConfig(server, agentID string) Config {
	if server == "" {
		server = "http://127.0.0.1:4317"
	}
	return Config{Server: server, AgentID: agentID, Output: "human"}
}

func ParseGlobal(args []string, defaults Config) (Config, []string, error) {
	cfg := defaults
	if cfg.Output == "" {
		cfg.Output = "human"
	}
	global := flag.NewFlagSet("vc", flag.ContinueOnError)
	global.SetOutput(io.Discard)
	global.StringVar(&cfg.Server, "server", cfg.Server, "backend URL")
	global.StringVar(&cfg.AgentID, "agent-id", cfg.AgentID, "agent identity")
	global.StringVar(&cfg.Output, "output", cfg.Output, "human or json")
	if err := global.Parse(args); err != nil {
		return Config{}, nil, err
	}
	out, err := normalizeOutput(cfg.Output)
	if err != nil {
		return Config{}, nil, err
	}
	cfg.Output = out
	cfg.Server = strings.TrimRight(cfg.Server, "/")
	return cfg, global.Args(), nil
}

func normalizeOutput(value string) (string, error) {
	v := strings.TrimSpace(strings.ToLower(value))
	if v == "" || v == "human" {
		return "human", nil
	}
	if v == "json" {
		return "json", nil
	}
	return "", fmt.Errorf("invalid output %q", value)
}

type Runner struct {
	service *coordinator.Service
}

func New(service *coordinator.Service) *Runner { return &Runner{service: service} }

func (r *Runner) Run(ctx context.Context, agent string, args []string) ([]byte, error) {
	if len(args) < 2 {
		return nil, errors.New("usage: vc [--server URL] [--agent-id ID] [--output human|json] <plan|task> <command>")
	}
	switch args[0] {
	case "plan":
		return r.plan(ctx, agent, args[1:])
	case "task":
		return r.task(ctx, agent, args[1:])
	default:
		return nil, fmt.Errorf("unknown resource %q", args[0])
	}
}

func (r *Runner) plan(ctx context.Context, agent string, args []string) ([]byte, error) {
	if len(args) == 0 {
		return nil, errors.New("plan command is required")
	}
	switch args[0] {
	case "create":
		fs := flag.NewFlagSet("plan create", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		title, description := "", ""
		fs.StringVar(&title, "title", "", "plan title")
		fs.StringVar(&description, "description", "", "plan description")
		if err := fs.Parse(args[1:]); err != nil {
			return nil, err
		}
		return r.service.CreatePlan(ctx, agent, title, description)
	case "list":
		return r.service.ListPlans(ctx, agent)
	case "show":
		if len(args) != 2 {
			return nil, errors.New("usage: vc plan show <plan-id>")
		}
		return r.service.GetPlan(ctx, agent, args[1])
	case "transition":
		if len(args) < 2 {
			return nil, errors.New("usage: vc plan transition <plan-id> --to STATUS")
		}
		fs := flag.NewFlagSet("plan transition", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		to := ""
		fs.StringVar(&to, "to", "", "target status")
		if err := fs.Parse(args[2:]); err != nil {
			return nil, err
		}
		return r.service.TransitionPlan(ctx, agent, args[1], to)
	default:
		return nil, fmt.Errorf("unknown plan command %q", args[0])
	}
}

func (r *Runner) task(ctx context.Context, agent string, args []string) ([]byte, error) {
	if len(args) < 2 {
		return nil, errors.New("task command is required")
	}
	switch args[0] {
	case "create":
		fs := flag.NewFlagSet("task create", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		title, spec := "", ""
		position := 0
		fs.StringVar(&title, "title", "", "task title")
		fs.StringVar(&spec, "spec", "", "task specification")
		fs.IntVar(&position, "position", 0, "graph position")
		if err := fs.Parse(args[2:]); err != nil {
			return nil, err
		}
		return r.service.CreateTask(ctx, agent, args[1], title, spec, position)
	case "dependency":
		return r.dependency(ctx, agent, args[1:])
	case "assign":
		if len(args) < 2 {
			return nil, errors.New("usage: vc task assign <task-id> --agent ID")
		}
		fs := flag.NewFlagSet("task assign", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		assignee := agent
		fs.StringVar(&assignee, "agent", assignee, "agent id")
		if err := fs.Parse(args[2:]); err != nil {
			return nil, err
		}
		return r.service.AssignTask(ctx, agent, args[1], assignee)
	case "transition":
		if len(args) < 2 {
			return nil, errors.New("usage: vc task transition <task-id> --to STATUS")
		}
		fs := flag.NewFlagSet("task transition", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		to := ""
		var ignored string
		fs.StringVar(&to, "to", "", "target status")
		fs.StringVar(&ignored, "agent", "", "agent id")
		if err := fs.Parse(args[2:]); err != nil {
			return nil, err
		}
		return r.service.TransitionTask(ctx, agent, args[1], to)
	case "result":
		if len(args) < 2 {
			return nil, errors.New("usage: vc task result <task-id> --value TEXT")
		}
		fs := flag.NewFlagSet("task result", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		value := ""
		var ignored string
		fs.StringVar(&value, "value", "", "task result")
		fs.StringVar(&ignored, "agent", "", "agent id")
		if err := fs.Parse(args[2:]); err != nil {
			return nil, err
		}
		return r.service.SetTaskResult(ctx, agent, args[1], value)
	case "log":
		if len(args) < 2 {
			return nil, errors.New("usage: vc task log <task-id> --message TEXT")
		}
		fs := flag.NewFlagSet("task log", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		level, message := "info", ""
		var ignored string
		fs.StringVar(&level, "level", level, "log level")
		fs.StringVar(&message, "message", "", "log message")
		fs.StringVar(&ignored, "agent", "", "agent id")
		if err := fs.Parse(args[2:]); err != nil {
			return nil, err
		}
		return r.service.AddTaskLog(ctx, agent, args[1], level, message, map[string]any{})
	default:
		return nil, fmt.Errorf("unknown task command %q", args[0])
	}
}

func (r *Runner) dependency(ctx context.Context, agent string, args []string) ([]byte, error) {
	if len(args) < 1 {
		return nil, errors.New("dependency command is required")
	}
	if args[0] != "add" && args[0] != "remove" {
		return nil, fmt.Errorf("unknown dependency command %q", args[0])
	}
	if len(args) < 2 {
		return nil, errors.New("usage: vc task dependency <add|remove> <task-id> --depends-on ID")
	}
	fs := flag.NewFlagSet("task dependency", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dependency := ""
	fs.StringVar(&dependency, "depends-on", "", "dependency task id")
	if err := fs.Parse(args[2:]); err != nil {
		return nil, err
	}
	if dependency == "" {
		return nil, errors.New("--depends-on is required")
	}
	if args[0] == "add" {
		return r.service.AddDependency(ctx, agent, args[1], dependency)
	}
	if err := r.service.RemoveDependency(ctx, agent, args[1], dependency); err != nil {
		return nil, err
	}
	return nil, nil
}
