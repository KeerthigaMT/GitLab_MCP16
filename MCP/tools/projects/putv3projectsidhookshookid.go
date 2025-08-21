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

func Putv3projectsidhookshookidHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
		hook_idVal, ok := args["hook_id"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: hook_id"), nil
		}
		hook_id, ok := hook_idVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: hook_id"), nil
		}
		url := fmt.Sprintf("%s/v3/projects/%s/hooks/%s", cfg.BaseURL, id, hook_id)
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

func CreatePutv3projectsidhookshookidTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("put_v3_projects_id_hooks_hook_id",
		mcp.WithDescription("Update an existing project hook"),
		mcp.WithString("id", mcp.Required(), mcp.Description("The ID of a project")),
		mcp.WithString("hook_id", mcp.Required(), mcp.Description("The ID of the hook to update")),
		mcp.WithString("url", mcp.Required(), mcp.Description("The URL to send the request to")),
		mcp.WithString("push_events", mcp.Description("Trigger hook on push events")),
		mcp.WithString("issues_events", mcp.Description("Trigger hook on issues events")),
		mcp.WithString("merge_requests_events", mcp.Description("Trigger hook on merge request events")),
		mcp.WithString("tag_push_events", mcp.Description("Trigger hook on tag push events")),
		mcp.WithString("note_events", mcp.Description("Trigger hook on note(comment) events")),
		mcp.WithString("build_events", mcp.Description("Trigger hook on build events")),
		mcp.WithString("pipeline_events", mcp.Description("Trigger hook on pipeline events")),
		mcp.WithString("wiki_page_events", mcp.Description("Trigger hook on wiki events")),
		mcp.WithString("enable_ssl_verification", mcp.Description("Do SSL verification when triggering the hook")),
		mcp.WithString("token", mcp.Description("Secret token to validate received payloads; this will not be returned in the response")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    Putv3projectsidhookshookidHandler(cfg),
	}
}
