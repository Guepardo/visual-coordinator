package cli

import (
	"context"
	"fmt"
	"io"
	"os"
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
	PrintDocument([]byte, string) error
	PrintOutline([]byte) error
	PrintReceipt([]byte) error
	PrintFeedbackList([]byte) error
	PrintFeedbackItem([]byte) error
}

type PrinterFactory func(mode string) Printer

type App struct {
	service func(server string) *coordinator.Service
	printer PrinterFactory
	stdin   io.Reader
}

func New(service func(server string) *coordinator.Service, printer PrinterFactory, stdin io.Reader) *App {
	if stdin == nil {
		stdin = strings.NewReader("")
	}
	return &App{service: service, printer: printer, stdin: stdin}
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
	return a.executeAndPrint(ctx, cmd, call, func(printer Printer, payload []byte) error {
		return printer.Print(payload)
	})
}

func (a *App) executeAndPrint(ctx context.Context, cmd *cli.Command, call func(context.Context, string) ([]byte, error), print func(Printer, []byte) error) error {
	payload, err := call(ctx, a.agent(cmd))
	if err != nil {
		return err
	}
	if len(payload) == 0 {
		return nil
	}
	return print(a.printer(cmd.String("output")), payload)
}

func (a *App) ifRevision(cmd *cli.Command) *int {
	if !cmd.IsSet("if-revision") {
		return nil
	}
	value := cmd.Int("if-revision")
	return &value
}

func (a *App) markdownInput(cmd *cli.Command) (*string, error) {
	if !cmd.IsSet("file") {
		return nil, nil
	}
	path := cmd.String("file")
	if path == "" {
		return nil, nil
	}
	var data []byte
	var err error
	if path == "-" {
		data, err = io.ReadAll(a.stdin)
		if err != nil {
			return nil, fmt.Errorf("read markdown from stdin: %w", err)
		}
	} else {
		data, err = os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read markdown file %q: %w", path, err)
		}
	}
	text := string(data)
	return &text, nil
}
