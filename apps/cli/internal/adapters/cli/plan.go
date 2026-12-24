package cli

import (
	"context"

	"github.com/urfave/cli/v3"
)

func (a *App) planCommand() *cli.Command {
	return &cli.Command{
		Name:  "plan",
		Usage: "manage plans",
		Commands: []*cli.Command{
			{
				Name: "create", Usage: "create a plan",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "title", Usage: "plan title", Required: true},
					&cli.StringFlag{Name: "description", Usage: "plan description"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return a.execute(ctx, cmd, func(ctx context.Context, agent string) ([]byte, error) {
						return a.coordinator(cmd).CreatePlan(ctx, agent, cmd.String("title"), cmd.String("description"))
					})
				},
			},
			{
				Name: "list", Usage: "list plans",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return a.execute(ctx, cmd, a.coordinator(cmd).ListPlans)
				},
			},
			{
				Name: "show", Usage: "show a plan",
				Arguments: []cli.Argument{&cli.StringArg{Name: "plan-id", Required: true}},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return a.execute(ctx, cmd, func(ctx context.Context, agent string) ([]byte, error) {
						return a.coordinator(cmd).GetPlan(ctx, agent, cmd.StringArg("plan-id"))
					})
				},
			},
			{
				Name: "transition", Usage: "transition a plan",
				Arguments: []cli.Argument{&cli.StringArg{Name: "plan-id", Required: true}},
				Flags:     []cli.Flag{&cli.StringFlag{Name: "to", Usage: "target status", Required: true}},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return a.execute(ctx, cmd, func(ctx context.Context, agent string) ([]byte, error) {
						return a.coordinator(cmd).TransitionPlan(ctx, agent, cmd.StringArg("plan-id"), cmd.String("to"))
					})
				},
			},
			a.submitCommand(),
			a.docCommand(),
			a.feedbackCommand(),
		},
	}
}

func (a *App) submitCommand() *cli.Command {
	return &cli.Command{
		Name: "submit", Usage: "submit the plan document for review",
		Arguments: []cli.Argument{&cli.StringArg{Name: "plan-id", Required: true}},
		Flags:     []cli.Flag{&cli.IntFlag{Name: "if-revision", Usage: "expected current revision"}},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			return a.executeAndPrint(ctx, cmd, func(ctx context.Context, agent string) ([]byte, error) {
				return a.coordinator(cmd).SubmitPlan(ctx, agent, cmd.StringArg("plan-id"), a.ifRevision(cmd))
			}, func(printer Printer, payload []byte) error {
				return printer.PrintReceipt(payload)
			})
		},
	}
}
