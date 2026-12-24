package cli

import (
	"context"

	"github.com/urfave/cli/v3"
)

func (a *App) feedbackCommand() *cli.Command {
	return &cli.Command{
		Name:  "feedback",
		Usage: "inspect and resolve document feedback",
		Commands: []*cli.Command{
			{
				Name: "list", Usage: "list feedback for a plan",
				Arguments: []cli.Argument{&cli.StringArg{Name: "plan-id", Required: true}},
				Flags:     []cli.Flag{&cli.BoolFlag{Name: "open", Usage: "list only open feedback"}},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return a.executeAndPrint(ctx, cmd, func(ctx context.Context, agent string) ([]byte, error) {
						return a.coordinator(cmd).ListFeedback(ctx, agent, cmd.StringArg("plan-id"), cmd.Bool("open"))
					}, func(printer Printer, payload []byte) error {
						return printer.PrintFeedbackList(payload)
					})
				},
			},
			{
				Name: "resolve", Usage: "mark feedback as addressed",
				Arguments: []cli.Argument{&cli.StringArg{Name: "feedback-id", Required: true}},
				Flags:     []cli.Flag{&cli.StringFlag{Name: "note", Usage: "resolution note"}},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return a.executeAndPrint(ctx, cmd, func(ctx context.Context, agent string) ([]byte, error) {
						return a.coordinator(cmd).ResolveFeedback(ctx, agent, cmd.StringArg("feedback-id"), cmd.String("note"))
					}, func(printer Printer, payload []byte) error {
						return printer.PrintFeedbackItem(payload)
					})
				},
			},
		},
	}
}
