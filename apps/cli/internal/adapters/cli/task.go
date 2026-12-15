package cli

import (
	"context"

	"github.com/urfave/cli/v3"
)

func (a *App) taskCommand() *cli.Command {
	return &cli.Command{
		Name:  "task",
		Usage: "manage tasks",
		Commands: []*cli.Command{
			{
				Name: "create", Usage: "create a task",
				Arguments: []cli.Argument{&cli.StringArg{Name: "plan-id", Required: true}},
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "title", Usage: "task title", Required: true},
					&cli.StringFlag{Name: "spec", Usage: "task specification"},
					&cli.IntFlag{Name: "position", Usage: "graph position"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return a.execute(ctx, cmd, func(ctx context.Context, agent string) ([]byte, error) {
						return a.coordinator(cmd).CreateTask(ctx, agent, cmd.StringArg("plan-id"), cmd.String("title"), cmd.String("spec"), cmd.Int("position"))
					})
				},
			},
			{
				Name: "show", Usage: "show task details",
				Arguments: []cli.Argument{&cli.StringArg{Name: "task-id", Required: true}},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return a.execute(ctx, cmd, func(ctx context.Context, agent string) ([]byte, error) {
						return a.coordinator(cmd).GetTask(ctx, agent, cmd.StringArg("task-id"))
					})
				},
			},
			{
				Name: "dependency", Usage: "manage task dependencies",
				Commands: []*cli.Command{
					a.dependencyCommand("add"),
					a.dependencyCommand("remove"),
				},
			},
			{
				Name: "assign", Usage: "assign a task",
				Arguments: []cli.Argument{&cli.StringArg{Name: "task-id", Required: true}},
				Flags:     []cli.Flag{&cli.StringFlag{Name: "agent", Usage: "assignee; defaults to --agent-id"}},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					assignee := cmd.String("agent")
					if assignee == "" {
						assignee = a.agent(cmd)
					}
					return a.execute(ctx, cmd, func(ctx context.Context, actor string) ([]byte, error) {
						return a.coordinator(cmd).AssignTask(ctx, actor, cmd.StringArg("task-id"), assignee)
					})
				},
			},
			{
				Name: "transition", Usage: "transition a task",
				Arguments: []cli.Argument{&cli.StringArg{Name: "task-id", Required: true}},
				Flags:     []cli.Flag{&cli.StringFlag{Name: "to", Usage: "target status", Required: true}, &cli.StringFlag{Name: "agent", Usage: "actor override"}},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return a.execute(ctx, cmd, func(ctx context.Context, actor string) ([]byte, error) {
						if value := cmd.String("agent"); value != "" {
							actor = value
						}
						return a.coordinator(cmd).TransitionTask(ctx, actor, cmd.StringArg("task-id"), cmd.String("to"))
					})
				},
			},
			{
				Name: "result", Usage: "publish a task result",
				Arguments: []cli.Argument{&cli.StringArg{Name: "task-id", Required: true}},
				Flags:     []cli.Flag{&cli.StringFlag{Name: "value", Usage: "task result", Required: true}, &cli.StringFlag{Name: "agent", Usage: "actor override"}},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return a.execute(ctx, cmd, func(ctx context.Context, actor string) ([]byte, error) {
						if value := cmd.String("agent"); value != "" {
							actor = value
						}
						return a.coordinator(cmd).SetTaskResult(ctx, actor, cmd.StringArg("task-id"), cmd.String("value"))
					})
				},
			},
			{
				Name: "log", Usage: "append an operational task log",
				Arguments: []cli.Argument{&cli.StringArg{Name: "task-id", Required: true}},
				Flags:     []cli.Flag{&cli.StringFlag{Name: "message", Usage: "log message", Required: true}, &cli.StringFlag{Name: "level", Value: "info", Usage: "log level"}, &cli.StringFlag{Name: "agent", Usage: "actor override"}},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return a.execute(ctx, cmd, func(ctx context.Context, actor string) ([]byte, error) {
						if value := cmd.String("agent"); value != "" {
							actor = value
						}
						return a.coordinator(cmd).AddTaskLog(ctx, actor, cmd.StringArg("task-id"), cmd.String("level"), cmd.String("message"), map[string]any{})
					})
				},
			},
		},
	}
}

func (a *App) dependencyCommand(name string) *cli.Command {
	return &cli.Command{
		Name: name, Usage: name + " a task dependency",
		Arguments: []cli.Argument{&cli.StringArg{Name: "task-id", Required: true}},
		Flags:     []cli.Flag{&cli.StringFlag{Name: "depends-on", Usage: "dependency task id", Required: true}},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			return a.execute(ctx, cmd, func(ctx context.Context, agent string) ([]byte, error) {
				if name == "add" {
					return a.coordinator(cmd).AddDependency(ctx, agent, cmd.StringArg("task-id"), cmd.String("depends-on"))
				}
				return nil, a.coordinator(cmd).RemoveDependency(ctx, agent, cmd.StringArg("task-id"), cmd.String("depends-on"))
			})
		},
	}
}
