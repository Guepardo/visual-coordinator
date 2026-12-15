package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"

	cliadapter "github.com/visual-coordinator/cli/internal/adapters/cli"
	"github.com/visual-coordinator/cli/internal/adapters/httpapi"
	"github.com/visual-coordinator/cli/internal/adapters/output"
	"github.com/visual-coordinator/cli/internal/application/coordinator"
)

func main() {
	if err := run(context.Background(), os.Args[1:], os.Getenv, os.Stdout, http.DefaultClient); err != nil {
		fmt.Fprintln(os.Stderr, "vc:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, getenv func(string) string, stdout io.Writer, httpClient *http.Client) error {
	defaults := cliadapter.DefaultConfig(getenv("VISUAL_COORDINATOR_URL"), getenv("VISUAL_COORDINATOR_AGENT_ID"))
	cfg, remaining, err := cliadapter.ParseGlobal(args, defaults)
	if err != nil {
		return err
	}

	gateway := httpapi.New(cfg.Server, httpClient)
	service := coordinator.New(gateway)
	runner := cliadapter.New(service)

	payload, err := runner.Run(ctx, cfg.AgentID, remaining)
	if err != nil {
		return err
	}
	return output.New(cfg.Output, stdout).Print(payload)
}
