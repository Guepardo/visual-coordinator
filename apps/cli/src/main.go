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
	if err := run(context.Background(), os.Args[1:], os.Getenv, os.Stdin, os.Stdout, http.DefaultClient); err != nil {
		fmt.Fprintln(os.Stderr, "vc:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, getenv func(string) string, stdin io.Reader, stdout io.Writer, httpClient *http.Client) error {
	defaults := cliadapter.DefaultConfig(getenv("VISUAL_COORDINATOR_URL"), getenv("VISUAL_COORDINATOR_AGENT_ID"))
	return cliadapter.New(func(server string) *coordinator.Service {
		return coordinator.New(httpapi.New(server, httpClient))
	}, func(mode string) cliadapter.Printer {
		return output.New(mode, stdout)
	}, stdin).Command(defaults).Run(ctx, append([]string{"vc"}, args...))
}
