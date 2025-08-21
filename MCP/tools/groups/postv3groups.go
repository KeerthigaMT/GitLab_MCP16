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

func Postv3groupsHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		url := fmt.Sprintf("%s/v3/groups", cfg.BaseURL)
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

func CreatePostv3groupsTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("post_v3_groups",
		mcp.WithDescription("Create a group. Available only for users who can create groups."),
		mcp.WithString("name", mcp.Required(), mcp.Description("The name of the group")),
		mcp.WithString("path", mcp.Required(), mcp.Description("The path of the group")),
		mcp.WithString("description", mcp.Description("The description of the group")),
		mcp.WithString("visibility_level", mcp.Description("The visibility level of the group")),
		mcp.WithString("lfs_enabled", mcp.Description("Enable/disable LFS for the projects in this group")),
		mcp.WithString("request_access_enabled", mcp.Description("Allow users to request member access")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    Postv3groupsHandler(cfg),
	}
}
