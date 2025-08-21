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

func Putv3projectsidservicesslackHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
		url := fmt.Sprintf("%s/v3/projects/%s/services/slack", cfg.BaseURL, id)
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

func CreatePutv3projectsidservicesslackTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("put_v3_projects_id_services_slack",
		mcp.WithDescription("Set slack service for project"),
		mcp.WithString("webhook", mcp.Required(), mcp.Description("The Slack webhook. e.g. https://hooks.slack.com/services/...")),
		mcp.WithString("new_issue_url", mcp.Description("The user name")),
		mcp.WithString("channel", mcp.Description("The channel name")),
		mcp.WithString("push_events", mcp.Description("Event will be triggered by a push to the repository")),
		mcp.WithString("issue_events", mcp.Description("Event will be triggered when an issue is created/updated/closed")),
		mcp.WithString("confidential_issue_events", mcp.Description("Event will be triggered when a confidential issue is created/updated/closed")),
		mcp.WithString("merge_request_events", mcp.Description("Event will be triggered when a merge request is created/updated/merged")),
		mcp.WithString("note_events", mcp.Description("Event will be triggered when someone adds a comment")),
		mcp.WithString("tag_push_events", mcp.Description("Event will be triggered when a new tag is pushed to the repository")),
		mcp.WithString("build_events", mcp.Description("Event will be triggered when a build status changes")),
		mcp.WithString("pipeline_events", mcp.Description("")),
		mcp.WithString("wiki_page_events", mcp.Description("Event will be triggered when a wiki page is created/updated")),
		mcp.WithString("id", mcp.Required(), mcp.Description("")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    Putv3projectsidservicesslackHandler(cfg),
	}
}
