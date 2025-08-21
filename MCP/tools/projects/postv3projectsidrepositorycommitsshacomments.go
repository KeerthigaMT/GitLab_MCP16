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

func Postv3projectsidrepositorycommitsshacommentsHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
		shaVal, ok := args["sha"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: sha"), nil
		}
		sha, ok := shaVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: sha"), nil
		}
		url := fmt.Sprintf("%s/v3/projects/%s/repository/commits/%s/comments", cfg.BaseURL, id, sha)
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

func CreatePostv3projectsidrepositorycommitsshacommentsTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("post_v3_projects_id_repository_commits_sha_comments",
		mcp.WithDescription("Post comment to commit"),
		mcp.WithString("id", mcp.Required(), mcp.Description("The ID of a project")),
		mcp.WithString("sha", mcp.Required(), mcp.Description("The commit's SHA")),
		mcp.WithString("note", mcp.Required(), mcp.Description("The text of the comment")),
		mcp.WithString("path", mcp.Description("The file path")),
		mcp.WithString("line", mcp.Required(), mcp.Description("The line number")),
		mcp.WithString("line_type", mcp.Required(), mcp.Description("The type of the line")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    Postv3projectsidrepositorycommitsshacommentsHandler(cfg),
	}
}
