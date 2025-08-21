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

func Putv3projectsidnotificationsettingsHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
		url := fmt.Sprintf("%s/v3/projects/%s/notification_settings", cfg.BaseURL, id)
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

func CreatePutv3projectsidnotificationsettingsTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("put_v3_projects_id_notification_settings",
		mcp.WithDescription("Update project level notification level settings, defaults to Global"),
		mcp.WithString("id", mcp.Required(), mcp.Description("The group ID or project ID or project NAMESPACE/PROJECT_NAME")),
		mcp.WithString("level", mcp.Description("The project notification level")),
		mcp.WithString("new_note", mcp.Description("Enable/disable this notification")),
		mcp.WithString("new_issue", mcp.Description("Enable/disable this notification")),
		mcp.WithString("reopen_issue", mcp.Description("Enable/disable this notification")),
		mcp.WithString("close_issue", mcp.Description("Enable/disable this notification")),
		mcp.WithString("reassign_issue", mcp.Description("Enable/disable this notification")),
		mcp.WithString("new_merge_request", mcp.Description("Enable/disable this notification")),
		mcp.WithString("reopen_merge_request", mcp.Description("Enable/disable this notification")),
		mcp.WithString("close_merge_request", mcp.Description("Enable/disable this notification")),
		mcp.WithString("reassign_merge_request", mcp.Description("Enable/disable this notification")),
		mcp.WithString("merge_merge_request", mcp.Description("Enable/disable this notification")),
		mcp.WithString("failed_pipeline", mcp.Description("Enable/disable this notification")),
		mcp.WithString("success_pipeline", mcp.Description("Enable/disable this notification")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    Putv3projectsidnotificationsettingsHandler(cfg),
	}
}
