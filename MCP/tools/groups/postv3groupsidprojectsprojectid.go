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

func Postv3groupsidprojectsprojectidHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
		project_idVal, ok := args["project_id"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: project_id"), nil
		}
		project_id, ok := project_idVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: project_id"), nil
		}
		url := fmt.Sprintf("%s/v3/groups/%s/projects/%s", cfg.BaseURL, id, project_id)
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

func CreatePostv3groupsidprojectsprojectidTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("post_v3_groups_id_projects_project_id",
		mcp.WithDescription("Transfer a project to the group namespace. Available only for admin."),
		mcp.WithString("id", mcp.Required(), mcp.Description("The ID of a group")),
		mcp.WithString("project_id", mcp.Required(), mcp.Description("The ID or path of the project")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    Postv3groupsidprojectsprojectidHandler(cfg),
	}
}
