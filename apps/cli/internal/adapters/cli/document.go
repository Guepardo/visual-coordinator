package cli

import (
	"context"

	"github.com/urfave/cli/v3"
)

func (a *App) docCommand() *cli.Command {
	return &cli.Command{
		Name:  "doc",
		Usage: "manage the plan markdown document",
		Commands: []*cli.Command{
			{
				Name: "outline", Usage: "show document revision and section outline",
				Arguments: []cli.Argument{&cli.StringArg{Name: "plan-id", Required: true}},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return a.executeAndPrint(ctx, cmd, func(ctx context.Context, agent string) ([]byte, error) {
						return a.coordinator(cmd).GetDocument(ctx, agent, cmd.StringArg("plan-id"))
					}, func(printer Printer, payload []byte) error {
						return printer.PrintOutline(payload)
					})
				},
			},
			{
				Name: "show", Usage: "show the document markdown or one section",
				Arguments: []cli.Argument{&cli.StringArg{Name: "plan-id", Required: true}},
				Flags:     []cli.Flag{&cli.StringFlag{Name: "section", Usage: "show only this section id"}},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return a.executeAndPrint(ctx, cmd, func(ctx context.Context, agent string) ([]byte, error) {
						return a.coordinator(cmd).GetDocument(ctx, agent, cmd.StringArg("plan-id"))
					}, func(printer Printer, payload []byte) error {
						return printer.PrintDocument(payload, cmd.String("section"))
					})
				},
			},
			{
				Name: "replace", Usage: "replace the whole document markdown",
				Arguments: []cli.Argument{&cli.StringArg{Name: "plan-id", Required: true}},
				Flags: []cli.Flag{
					&cli.IntFlag{Name: "if-revision", Usage: "expected current revision"},
					&cli.StringFlag{Name: "file", Usage: "markdown source: - for stdin or a file path"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					markdown, err := a.markdownInput(cmd)
					if err != nil {
						return err
					}
					return a.executeAndPrint(ctx, cmd, func(ctx context.Context, agent string) ([]byte, error) {
						return a.coordinator(cmd).ReplaceDocument(ctx, agent, cmd.StringArg("plan-id"), a.ifRevision(cmd), markdown)
					}, func(printer Printer, payload []byte) error {
						return printer.PrintReceipt(payload)
					})
				},
			},
			{
				Name: "set", Usage: "replace a section body and optionally heading or level",
				Arguments: []cli.Argument{
					&cli.StringArg{Name: "plan-id", Required: true},
					&cli.StringArg{Name: "section-id", Required: true},
				},
				Flags: []cli.Flag{
					&cli.IntFlag{Name: "if-revision", Usage: "expected current revision"},
					&cli.StringFlag{Name: "heading", Usage: "new section heading"},
					&cli.IntFlag{Name: "level", Usage: "new section level (0-6)"},
					&cli.StringFlag{Name: "file", Usage: "markdown source: - for stdin or a file path"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					markdown, err := a.markdownInput(cmd)
					if err != nil {
						return err
					}
					var heading *string
					if cmd.IsSet("heading") {
						value := cmd.String("heading")
						heading = &value
					}
					var level *int
					if cmd.IsSet("level") {
						value := cmd.Int("level")
						level = &value
					}
					return a.executeAndPrint(ctx, cmd, func(ctx context.Context, agent string) ([]byte, error) {
						return a.coordinator(cmd).SetSection(ctx, agent, cmd.StringArg("plan-id"), cmd.StringArg("section-id"), a.ifRevision(cmd), heading, level, markdown)
					}, func(printer Printer, payload []byte) error {
						return printer.PrintReceipt(payload)
					})
				},
			},
			{
				Name: "append", Usage: "append markdown to a section body",
				Arguments: []cli.Argument{
					&cli.StringArg{Name: "plan-id", Required: true},
					&cli.StringArg{Name: "section-id", Required: true},
				},
				Flags: []cli.Flag{
					&cli.IntFlag{Name: "if-revision", Usage: "expected current revision"},
					&cli.StringFlag{Name: "file", Usage: "markdown source: - for stdin or a file path"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					markdown, err := a.markdownInput(cmd)
					if err != nil {
						return err
					}
					return a.executeAndPrint(ctx, cmd, func(ctx context.Context, agent string) ([]byte, error) {
						return a.coordinator(cmd).AppendSection(ctx, agent, cmd.StringArg("plan-id"), cmd.StringArg("section-id"), a.ifRevision(cmd), markdown)
					}, func(printer Printer, payload []byte) error {
						return printer.PrintReceipt(payload)
					})
				},
			},
			{
				Name: "add", Usage: "add a new section to the document",
				Arguments: []cli.Argument{&cli.StringArg{Name: "plan-id", Required: true}},
				Flags: []cli.Flag{
					&cli.IntFlag{Name: "if-revision", Usage: "expected current revision"},
					&cli.StringFlag{Name: "heading", Usage: "section heading"},
					&cli.IntFlag{Name: "level", Value: 1, Usage: "section level (0-6)"},
					&cli.StringFlag{Name: "after", Usage: "insert after this section id"},
					&cli.StringFlag{Name: "file", Usage: "markdown source: - for stdin or a file path"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					markdown, err := a.markdownInput(cmd)
					if err != nil {
						return err
					}
					return a.executeAndPrint(ctx, cmd, func(ctx context.Context, agent string) ([]byte, error) {
						return a.coordinator(cmd).AddSection(ctx, agent, cmd.StringArg("plan-id"), a.ifRevision(cmd), cmd.String("heading"), cmd.Int("level"), markdown, cmd.String("after"))
					}, func(printer Printer, payload []byte) error {
						return printer.PrintReceipt(payload)
					})
				},
			},
			{
				Name: "remove", Usage: "remove a section from the document",
				Arguments: []cli.Argument{
					&cli.StringArg{Name: "plan-id", Required: true},
					&cli.StringArg{Name: "section-id", Required: true},
				},
				Flags: []cli.Flag{&cli.IntFlag{Name: "if-revision", Usage: "expected current revision"}},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					return a.executeAndPrint(ctx, cmd, func(ctx context.Context, agent string) ([]byte, error) {
						return a.coordinator(cmd).RemoveSection(ctx, agent, cmd.StringArg("plan-id"), cmd.StringArg("section-id"), a.ifRevision(cmd))
					}, func(printer Printer, payload []byte) error {
						return printer.PrintReceipt(payload)
					})
				},
			},
		},
	}
}
