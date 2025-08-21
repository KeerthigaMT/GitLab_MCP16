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

func Postv3projectsuseruseridHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]any)
		if !ok {
			return mcp.NewToolResultError("Invalid arguments object"), nil
		}
		user_idVal, ok := args["user_id"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: user_id"), nil
		}
		user_id, ok := user_idVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: user_id"), nil
		}
		url := fmt.Sprintf("%s/v3/projects/user/%s", cfg.BaseURL, user_id)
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

func CreatePostv3projectsuseruseridTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("post_v3_projects_user_user_id",
		mcp.WithDescription("Create new project for a specified user. Only available to admin users."),
		mcp.WithString("name", mcp.Required(), mcp.Description("The name of the project")),
		mcp.WithString("user_id", mcp.Required(), mcp.Description("The ID of a user")),
		mcp.WithString("default_branch", mcp.Description("The default branch of the project")),
		mcp.WithString("description", mcp.Description("The description of the project")),
		mcp.WithString("issues_enabled", mcp.Description("Flag indication if the issue tracker is enabled")),
		mcp.WithString("merge_requests_enabled", mcp.Description("Flag indication if merge requests are enabled")),
		mcp.WithString("wiki_enabled", mcp.Description("Flag indication if the wiki is enabled")),
		mcp.WithString("builds_enabled", mcp.Description("Flag indication if builds are enabled")),
		mcp.WithString("snippets_enabled", mcp.Description("Flag indication if snippets are enabled")),
		mcp.WithString("shared_runners_enabled", mcp.Description("Flag indication if shared runners are enabled for that project")),
		mcp.WithString("container_registry_enabled", mcp.Description("Flag indication if the container registry is enabled for that project")),
		mcp.WithString("lfs_enabled", mcp.Description("Flag indication if Git LFS is enabled for that project")),
		mcp.WithString("public", mcp.Description("Create a public project. The same as visibility_level = 20.")),
		mcp.WithString("visibility_level", mcp.Description("Create a public project. The same as visibility_level = 20.")),
		mcp.WithString("public_builds", mcp.Description("Perform public builds")),
		mcp.WithString("request_access_enabled", mcp.Description("Allow users to request member access")),
		mcp.WithString("only_allow_merge_if_build_succeeds", mcp.Description("Only allow to merge if builds succeed")),
		mcp.WithString("only_allow_merge_if_all_discussions_are_resolved", mcp.Description("Only allow to merge if all discussions are resolved")),
		mcp.WithString("namespace_id", mcp.Description("Namespace ID for the new project. Default to the user namespace.")),
		mcp.WithString("import_url", mcp.Description("URL from which the project is imported")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    Postv3projectsuseruseridHandler(cfg),
	}
}
