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

func Postv3projectsidshareHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
		url := fmt.Sprintf("%s/v3/projects/%s/share", cfg.BaseURL, id)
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

func CreatePostv3projectsidshareTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("post_v3_projects_id_share",
		mcp.WithDescription("Share the project with a group"),
		mcp.WithString("id", mcp.Required(), mcp.Description("The ID of a project")),
		mcp.WithString("group_id", mcp.Required(), mcp.Description("The ID of a group")),
		mcp.WithString("group_access", mcp.Required(), mcp.Description("The group access level")),
		mcp.WithString("expires_at", mcp.Description("Share expiration date")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    Postv3projectsidshareHandler(cfg),
	}
}
