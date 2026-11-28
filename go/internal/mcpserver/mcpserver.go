// Package mcpserver is the plugin's stdio MCP server: a thin client that
// lets Claude read a work item's cost and assign the current branch.
package mcpserver

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/smallbatch-apps/line-item/go/internal/client"
	"github.com/smallbatch-apps/line-item/go/internal/config"
	"github.com/smallbatch-apps/line-item/go/internal/workitem"
)

type costArgs struct {
	WorkItemKey string `json:"work_item_key,omitempty" jsonschema:"ticket key such as ABC-123; defaults to the current branch's work item"`
}

type assignArgs struct {
	WorkItemKey string `json:"work_item_key" jsonschema:"ticket key such as ABC-123"`
}

// Run serves MCP over stdio for the project in dir.
func Run(ctx context.Context, dir, version string) error {
	return New(dir, version).Run(ctx, &mcp.StdioTransport{})
}

func New(dir, version string) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "line-item", Version: version}, nil)

	mcp.AddTool(s, &mcp.Tool{
		Name: "get_cost_summary",
		Description: "Report the AI cost recorded so far for a work item (a ticket), broken down by category and model. " +
			"Use it only when the user asks what something has cost. Don't call it unprompted or to monitor your own spending.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, a costArgs) (*mcp.CallToolResult, any, error) {
		return text(costSummary(ctx, dir, strings.TrimSpace(a.WorkItemKey))), nil, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name: "set_work_item",
		Description: "Assign the current git branch to a work item (a ticket key such as ABC-123), so the AI cost of work " +
			"on this branch is attributed to that ticket. Use it when the user says which ticket the work is for.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, a assignArgs) (*mcp.CallToolResult, any, error) {
		return text(assign(dir, strings.TrimSpace(a.WorkItemKey))), nil, nil
	})

	return s
}

func costSummary(ctx context.Context, dir, key string) string {
	cfg := config.Load(dir)
	if key == "" {
		r, err := workitem.NewResolver(cfg.BranchPattern)
		if err != nil {
			return "LINE_ITEM_BRANCH_PATTERN is not a valid regex: " + err.Error()
		}
		branch := workitem.CurrentBranch(dir)
		if key, _ = r.Explain(dir, branch); key == "" {
			return fmt.Sprintf("Branch %q has no work item, so there is no ticket to report on. Name a work item key, or assign this branch with set_work_item.", branch)
		}
	}
	c, err := client.New(cfg.URL, cfg.Token)
	if err != nil {
		return err.Error()
	}
	cost, err := c.WorkItemCost(ctx, key)
	if err != nil {
		return "Couldn't fetch cost from the line-item server: " + err.Error()
	}
	return client.Summary(cost)
}

func assign(dir, key string) string {
	if key == "" {
		return "A work item key is required."
	}
	branch := workitem.CurrentBranch(dir)
	if branch == "" {
		return "Not on a git branch, so there is nothing to assign."
	}
	if err := workitem.Assign(dir, branch, key); err != nil {
		return "Couldn't write the assignment to git config: " + err.Error()
	}
	return fmt.Sprintf("Branch %q is now assigned to %s. Its cost from here on will be attributed to that ticket.", branch, key)
}

func text(s string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: s}}}
}
