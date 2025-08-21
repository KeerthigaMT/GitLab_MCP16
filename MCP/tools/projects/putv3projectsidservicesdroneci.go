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

func Putv3projectsidservicesdroneciHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
		url := fmt.Sprintf("%s/v3/projects/%s/services/drone-ci", cfg.BaseURL, id)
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

func CreatePutv3projectsidservicesdroneciTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("put_v3_projects_id_services_drone-ci",
		mcp.WithDescription("Set drone-ci service for project"),
		mcp.WithString("token", mcp.Required(), mcp.Description("Drone CI token")),
		mcp.WithString("drone_url", mcp.Required(), mcp.Description("Drone CI URL")),
		mcp.WithString("enable_ssl_verification", mcp.Description("Enable SSL verification for communication")),
		mcp.WithString("push_events", mcp.Description("Event will be triggered by a push to the repository")),
		mcp.WithString("merge_request_events", mcp.Description("Event will be triggered when a merge request is created/updated/merged")),
		mcp.WithString("tag_push_events", mcp.Description("Event will be triggered when a new tag is pushed to the repository")),
		mcp.WithString("id", mcp.Required(), mcp.Description("")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    Putv3projectsidservicesdroneciHandler(cfg),
	}
}
