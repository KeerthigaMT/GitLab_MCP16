package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/gitlab/mcp-server/config"
	"github.com/gitlab/mcp-server/models"
	"github.com/mark3labs/mcp-go/mcp"
)

func Postv3projectsidissuesHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]any)
		if !ok {
			return mcp.NewToolResultError("Invalid arguments object"), nil
		}
		idVal, ok := args["id"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: id"), nil
		}
		id, ok := idVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: id"), nil
		}
		url := fmt.Sprintf("%s/v3/projects/%s/issues", cfg.BaseURL, id)
		req, err := http.NewRequest("POST", url, nil)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to create request", err), nil
		}
		// No authentication required for this endpoint
		req.Header.Set("Accept", "application/json")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Request failed", err), nil
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to read response body", err), nil
		}

		if resp.StatusCode >= 400 {
			return mcp.NewToolResultError(fmt.Sprintf("API error: %s", body)), nil
		}
		// Use properly typed response
		var result map[string]interface{}
		if err := json.Unmarshal(body, &result); err != nil {
			// Fallback to raw text if unmarshaling fails
			return mcp.NewToolResultText(string(body)), nil
		}

		prettyJSON, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to format JSON", err), nil
		}

		return mcp.NewToolResultText(string(prettyJSON)), nil
	}
}

func CreatePostv3projectsidissuesTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("post_v3_projects_id_issues",
		mcp.WithDescription("Create a new project issue"),
		mcp.WithString("id", mcp.Required(), mcp.Description("The ID of a project")),
		mcp.WithString("title", mcp.Required(), mcp.Description("The title of an issue")),
		mcp.WithString("created_at", mcp.Description("Date time when the issue was created. Available only for admins and project owners.")),
		mcp.WithString("merge_request_for_resolving_discussions", mcp.Description("The IID of a merge request for which to resolve discussions")),
		mcp.WithString("description", mcp.Description("The description of an issue")),
		mcp.WithString("assignee_id", mcp.Description("The ID of a user to assign issue")),
		mcp.WithString("milestone_id", mcp.Description("The ID of a milestone to assign issue")),
		mcp.WithString("labels", mcp.Description("Comma-separated list of label names")),
		mcp.WithString("due_date", mcp.Description("Date time string in the format YEAR-MONTH-DAY")),
		mcp.WithString("confidential", mcp.Description("Boolean parameter if the issue should be confidential")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    Postv3projectsidissuesHandler(cfg),
	}
}
