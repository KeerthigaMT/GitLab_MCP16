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

func Putv3notificationsettingsHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		url := fmt.Sprintf("%s/v3/notification_settings", cfg.BaseURL)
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

func CreatePutv3notificationsettingsTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("put_v3_notification_settings",
		mcp.WithDescription("Update global notification level settings and email, defaults to Participate"),
		mcp.WithString("level", mcp.Description("The global notification level")),
		mcp.WithString("notification_email", mcp.Description("The email address to send notifications")),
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
		Handler:    Putv3notificationsettingsHandler(cfg),
	}
}
