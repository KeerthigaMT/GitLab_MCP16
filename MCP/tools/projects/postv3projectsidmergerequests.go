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

func Postv3projectsidmergerequestsHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
		url := fmt.Sprintf("%s/v3/projects/%s/merge_requests", cfg.BaseURL, id)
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

func CreatePostv3projectsidmergerequestsTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("post_v3_projects_id_merge_requests",
		mcp.WithDescription("Create a merge request"),
		mcp.WithString("id", mcp.Required(), mcp.Description("The ID of a project")),
		mcp.WithString("title", mcp.Required(), mcp.Description("The title of the merge request")),
		mcp.WithString("source_branch", mcp.Required(), mcp.Description("The source branch")),
		mcp.WithString("target_branch", mcp.Required(), mcp.Description("The target branch")),
		mcp.WithString("target_project_id", mcp.Description("The target project of the merge request defaults to the :id of the project")),
		mcp.WithString("description", mcp.Description("The description of the merge request")),
		mcp.WithString("assignee_id", mcp.Description("The ID of a user to assign the merge request")),
		mcp.WithString("milestone_id", mcp.Description("The ID of a milestone to assign the merge request")),
		mcp.WithString("labels", mcp.Description("Comma-separated list of label names")),
		mcp.WithString("remove_source_branch", mcp.Description("Remove source branch when merging")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    Postv3projectsidmergerequestsHandler(cfg),
	}
}
