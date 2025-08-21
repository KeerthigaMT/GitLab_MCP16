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

func Putv3projectsidissuesissueidHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
		issue_idVal, ok := args["issue_id"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: issue_id"), nil
		}
		issue_id, ok := issue_idVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: issue_id"), nil
		}
		url := fmt.Sprintf("%s/v3/projects/%s/issues/%s", cfg.BaseURL, id, issue_id)
		req, err := http.NewRequest("PUT", url, nil)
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

func CreatePutv3projectsidissuesissueidTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("put_v3_projects_id_issues_issue_id",
		mcp.WithDescription("Update an existing issue"),
		mcp.WithString("id", mcp.Required(), mcp.Description("The ID of a project")),
		mcp.WithString("issue_id", mcp.Required(), mcp.Description("The ID of a project issue")),
		mcp.WithString("title", mcp.Description("The title of an issue")),
		mcp.WithString("updated_at", mcp.Description("Date time when the issue was updated. Available only for admins and project owners.")),
		mcp.WithString("state_event", mcp.Description("State of the issue")),
		mcp.WithString("description", mcp.Description("The description of an issue")),
		mcp.WithString("assignee_id", mcp.Description("The ID of a user to assign issue")),
		mcp.WithString("milestone_id", mcp.Description("The ID of a milestone to assign issue")),
		mcp.WithString("labels", mcp.Description("Comma-separated list of label names")),
		mcp.WithString("due_date", mcp.Description("Date time string in the format YEAR-MONTH-DAY")),
		mcp.WithString("confidential", mcp.Description("Boolean parameter if the issue should be confidential")),
		mcp.WithString("created_at", mcp.Description("")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    Putv3projectsidissuesissueidHandler(cfg),
	}
}
