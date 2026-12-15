package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/visual-coordinator/cli/internal/application/coordinator"
)

type Gateway struct {
	baseURL    string
	httpClient *http.Client
}

func New(baseURL string, httpClient *http.Client) *Gateway {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &Gateway{baseURL: strings.TrimRight(baseURL, "/"), httpClient: httpClient}
}

func (g *Gateway) CreatePlan(ctx context.Context, agentID string, in coordinator.Plan) ([]byte, error) {
	return g.do(ctx, http.MethodPost, "/api/cli/plans", agentID, map[string]string{"title": in.Title, "description": in.Description})
}
func (g *Gateway) ListPlans(ctx context.Context, agentID string) ([]byte, error) {
	return g.do(ctx, http.MethodGet, "/api/plans", agentID, nil)
}
func (g *Gateway) GetPlan(ctx context.Context, agentID, planID string) ([]byte, error) {
	return g.do(ctx, http.MethodGet, "/api/plans/"+url.PathEscape(planID), agentID, nil)
}
func (g *Gateway) TransitionPlan(ctx context.Context, agentID, planID string, in coordinator.Transition) ([]byte, error) {
	return g.do(ctx, http.MethodPost, "/api/cli/plans/"+url.PathEscape(planID)+"/transition", agentID, map[string]string{"to": in.To})
}
func (g *Gateway) CreateTask(ctx context.Context, agentID, planID string, in coordinator.Task) ([]byte, error) {
	return g.do(ctx, http.MethodPost, "/api/cli/plans/"+url.PathEscape(planID)+"/tasks", agentID, map[string]any{"title": in.Title, "spec": in.Spec, "position": in.Position})
}
func (g *Gateway) GetTask(ctx context.Context, agentID, taskID string) ([]byte, error) {
	return g.do(ctx, http.MethodGet, "/api/cli/tasks/"+url.PathEscape(taskID), agentID, nil)
}
func (g *Gateway) AddDependency(ctx context.Context, agentID, taskID string, in coordinator.Dependency) ([]byte, error) {
	return g.do(ctx, http.MethodPost, "/api/cli/tasks/"+url.PathEscape(taskID)+"/dependencies", agentID, map[string]string{"depends_on_task_id": in.DependsOnTaskID})
}
func (g *Gateway) RemoveDependency(ctx context.Context, agentID, taskID, dependsOnTaskID string) error {
	_, err := g.do(ctx, http.MethodDelete, "/api/cli/tasks/"+url.PathEscape(taskID)+"/dependencies/"+url.PathEscape(dependsOnTaskID), agentID, nil)
	return err
}
func (g *Gateway) AssignTask(ctx context.Context, agentID, taskID string, in coordinator.Assignment) ([]byte, error) {
	return g.do(ctx, http.MethodPost, "/api/cli/tasks/"+url.PathEscape(taskID)+"/assign", agentID, map[string]string{"agent_id": in.AgentID})
}
func (g *Gateway) TransitionTask(ctx context.Context, agentID, taskID string, in coordinator.Transition) ([]byte, error) {
	return g.do(ctx, http.MethodPost, "/api/cli/tasks/"+url.PathEscape(taskID)+"/transition", agentID, map[string]string{"to": in.To})
}
func (g *Gateway) SetTaskResult(ctx context.Context, agentID, taskID string, in coordinator.Result) ([]byte, error) {
	return g.do(ctx, http.MethodPut, "/api/cli/tasks/"+url.PathEscape(taskID)+"/result", agentID, map[string]string{"result": in.Value})
}
func (g *Gateway) AddTaskLog(ctx context.Context, agentID, taskID string, in coordinator.Log) ([]byte, error) {
	return g.do(ctx, http.MethodPost, "/api/cli/tasks/"+url.PathEscape(taskID)+"/logs", agentID, map[string]any{"level": in.Level, "message": in.Message, "metadata": in.Metadata})
}

func (g *Gateway) do(ctx context.Context, method, path, agentID string, body any) ([]byte, error) {
	var data io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		data = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, g.baseURL+path, data)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if agentID != "" {
		req.Header.Set("X-Agent-Id", agentID)
	}
	resp, err := g.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	decoded, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("backend returned %s: %s", resp.Status, strings.TrimSpace(string(decoded)))
	}
	return decoded, nil
}
