package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/urfave/cli/v3"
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

type Printer interface {
	Print([]byte) error
}

type PrinterFactory func(mode string) Printer

type App struct {
	service func(server string) *coordinator.Service
	printer PrinterFactory
}

func New(service func(server string) *coordinator.Service, printer PrinterFactory) *App {
	return &App{service: service, printer: printer}
}

func (a *App) Command(defaults Config) *cli.Command {
	return &cli.Command{
		Name:                  "vc",
		Usage:                 "coordinate plans and tasks through the Visual Coordinator backend",
		EnableShellCompletion: true,
		Suggest:               true,
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "server", Value: defaults.Server, Usage: "backend URL"},
			&cli.StringFlag{Name: "agent-id", Value: defaults.AgentID, Usage: "agent identity", Sources: cli.EnvVars("VISUAL_COORDINATOR_AGENT_ID")},
			&cli.StringFlag{Name: "output", Value: defaults.Output, Usage: "output format: human or json"},
		},
		Before: func(ctx context.Context, cmd *cli.Command) (context.Context, error) {
			value := strings.ToLower(strings.TrimSpace(cmd.String("output")))
			if value != "human" && value != "json" {
				return ctx, fmt.Errorf("invalid output %q", cmd.String("output"))
			}
			return ctx, nil
		},
		Action: func(context.Context, *cli.Command) error {
			return fmt.Errorf("usage: vc [global options] <plan|task> <command>")
		},
		Commands: []*cli.Command{
			a.planCommand(),
			a.taskCommand(),
		},
	}
}

func (a *App) agent(cmd *cli.Command) string { return cmd.String("agent-id") }

func (a *App) coordinator(cmd *cli.Command) *coordinator.Service {
	return a.service(cmd.String("server"))
}

func (a *App) execute(ctx context.Context, cmd *cli.Command, call func(context.Context, string) ([]byte, error)) error {
	payload, err := call(ctx, a.agent(cmd))
	if err != nil {
		return err
	}
	if len(payload) == 0 {
		return nil
	}
	return a.printer(cmd.String("output")).Print(payload)
}
