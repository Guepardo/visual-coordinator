package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

type client struct {
	baseURL, agent, output string
	httpClient             *http.Client
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "vc:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: vc [--server URL] [--agent-id ID] [--output human|json] <plan|task> <command>")
	}
	server := envOr("VISUAL_COORDINATOR_URL", "http://127.0.0.1:4317")
	agent := os.Getenv("VISUAL_COORDINATOR_AGENT_ID")
	output := "human"
	global := flag.NewFlagSet("vc", flag.ContinueOnError)
	global.SetOutput(io.Discard)
	global.StringVar(&server, "server", server, "backend URL")
	global.StringVar(&agent, "agent-id", agent, "agent identity")
	global.StringVar(&output, "output", output, "human or json")
	if err := global.Parse(args); err != nil {
		return err
	}
	remaining := global.Args()
	if len(remaining) < 2 {
		return errors.New("a resource and command are required")
	}
	c := &client{baseURL: strings.TrimRight(server, "/"), agent: agent, output: output, httpClient: http.DefaultClient}
	switch remaining[0] {
	case "plan":
		return c.plan(remaining[1:])
	case "task":
		return c.task(remaining[1:])
	default:
		return fmt.Errorf("unknown resource %q", remaining[0])
	}
}

func (c *client) plan(args []string) error {
	if len(args) == 0 {
		return errors.New("plan command is required")
	}
	switch args[0] {
	case "create":
		fs := flag.NewFlagSet("plan create", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		title, description := "", ""
		fs.StringVar(&title, "title", "", "plan title")
		fs.StringVar(&description, "description", "", "plan description")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if title == "" {
			return errors.New("--title is required")
		}
		return c.request(http.MethodPost, "/api/cli/plans", map[string]string{"title": title, "description": description})
	case "list":
		return c.request(http.MethodGet, "/api/plans", nil)
	case "show":
		if len(args) != 2 {
			return errors.New("usage: vc plan show <plan-id>")
		}
		return c.request(http.MethodGet, "/api/plans/"+args[1], nil)
	case "transition":
		if len(args) < 2 {
			return errors.New("usage: vc plan transition <plan-id> --to STATUS")
		}
		fs := flag.NewFlagSet("plan transition", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		to := ""
		fs.StringVar(&to, "to", "", "target status")
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		if to == "" {
			return errors.New("--to is required")
		}
		return c.request(http.MethodPost, "/api/cli/plans/"+args[1]+"/transition", map[string]string{"to": to})
	default:
		return fmt.Errorf("unknown plan command %q", args[0])
	}
}

func (c *client) task(args []string) error {
	if len(args) < 2 {
		return errors.New("task command is required")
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
			return err
		}
		if title == "" {
			return errors.New("--title is required")
		}
		return c.request(http.MethodPost, "/api/cli/plans/"+args[1]+"/tasks", map[string]any{"title": title, "spec": spec, "position": position})
	case "dependency":
		return c.dependency(args[1:])
	case "assign":
		if len(args) < 2 {
			return errors.New("usage: vc task assign <task-id> --agent ID")
		}
		fs := flag.NewFlagSet("task assign", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		agent := c.agent
		fs.StringVar(&agent, "agent", agent, "agent id")
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		if agent == "" {
			return errors.New("--agent or --agent-id is required")
		}
		return c.requestWithAgent(http.MethodPost, "/api/cli/tasks/"+args[1]+"/assign", map[string]string{"agent_id": agent}, agent)
	case "transition":
		fs := flag.NewFlagSet("task transition", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		to, agent := "", c.agent
		fs.StringVar(&to, "to", "", "target status")
		fs.StringVar(&agent, "agent", agent, "agent id")
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		if to == "" {
			return errors.New("--to is required")
		}
		return c.requestWithAgent(http.MethodPost, "/api/cli/tasks/"+args[1]+"/transition", map[string]string{"to": to}, agent)
	case "result":
		fs := flag.NewFlagSet("task result", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		result, agent := "", c.agent
		fs.StringVar(&result, "value", "", "task result")
		fs.StringVar(&agent, "agent", agent, "agent id")
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		return c.requestWithAgent(http.MethodPut, "/api/cli/tasks/"+args[1]+"/result", map[string]string{"result": result}, agent)
	case "log":
		fs := flag.NewFlagSet("task log", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		level, message, agent := "info", "", c.agent
		fs.StringVar(&level, "level", level, "log level")
		fs.StringVar(&message, "message", "", "log message")
		fs.StringVar(&agent, "agent", agent, "agent id")
		if err := fs.Parse(args[2:]); err != nil {
			return err
		}
		if message == "" {
			return errors.New("--message is required")
		}
		return c.requestWithAgent(http.MethodPost, "/api/cli/tasks/"+args[1]+"/logs", map[string]any{"level": level, "message": message, "metadata": map[string]any{}}, agent)
	default:
		return fmt.Errorf("unknown task command %q", args[0])
	}
}

func (c *client) dependency(args []string) error {
	if len(args) < 1 {
		return errors.New("dependency command is required")
	}
	if args[0] != "add" && args[0] != "remove" {
		return fmt.Errorf("unknown dependency command %q", args[0])
	}
	if len(args) < 2 {
		return errors.New("usage: vc task dependency <add|remove> <task-id> --depends-on ID")
	}
	fs := flag.NewFlagSet("task dependency", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dependency := ""
	fs.StringVar(&dependency, "depends-on", "", "dependency task id")
	if err := fs.Parse(args[2:]); err != nil {
		return err
	}
	if dependency == "" {
		return errors.New("--depends-on is required")
	}
	path := "/api/cli/tasks/" + args[1] + "/dependencies/" + dependency
	if args[0] == "add" {
		return c.request(http.MethodPost, "/api/cli/tasks/"+args[1]+"/dependencies", map[string]string{"depends_on_task_id": dependency})
	}
	return c.request(http.MethodDelete, path, nil)
}

func (c *client) request(method, path string, body any) error {
	return c.requestWithAgent(method, path, body, c.agent)
}
func (c *client) requestWithAgent(method, path string, body any, agent string) error {
	var data io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return err
		}
		data = bytes.NewReader(encoded)
	}
	req, err := http.NewRequest(method, c.baseURL+path, data)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if agent != "" {
		req.Header.Set("X-Agent-Id", agent)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	decoded, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("backend returned %s: %s", resp.Status, strings.TrimSpace(string(decoded)))
	}
	if len(decoded) == 0 {
		return nil
	}
	if c.output == "json" {
		fmt.Println(string(decoded))
		return nil
	}
	var value any
	if err := json.Unmarshal(decoded, &value); err != nil {
		fmt.Println(string(decoded))
		return nil
	}
	pretty, _ := json.MarshalIndent(value, "", "  ")
	fmt.Println(string(pretty))
	return nil
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
