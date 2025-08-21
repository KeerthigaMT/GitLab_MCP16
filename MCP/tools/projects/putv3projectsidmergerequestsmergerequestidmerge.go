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

func Putv3projectsidmergerequestsmergerequestidmergeHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
		merge_request_idVal, ok := args["merge_request_id"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: merge_request_id"), nil
		}
		merge_request_id, ok := merge_request_idVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: merge_request_id"), nil
		}
		url := fmt.Sprintf("%s/v3/projects/%s/merge_requests/%s/merge", cfg.BaseURL, id, merge_request_id)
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

func CreatePutv3projectsidmergerequestsmergerequestidmergeTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("put_v3_projects_id_merge_requests_merge_request_id_merge",
		mcp.WithDescription("Merge a merge request"),
		mcp.WithString("id", mcp.Required(), mcp.Description("The ID of a project")),
		mcp.WithString("merge_commit_message", mcp.Description("Custom merge commit message")),
		mcp.WithString("should_remove_source_branch", mcp.Description("When true, the source branch will be deleted if possible")),
		mcp.WithString("merge_when_build_succeeds", mcp.Description("When true, this merge request will be merged when the pipeline succeeds")),
		mcp.WithString("sha", mcp.Description("When present, must have the HEAD SHA of the source branch")),
		mcp.WithString("merge_request_id", mcp.Required(), mcp.Description("")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    Putv3projectsidmergerequestsmergerequestidmergeHandler(cfg),
	}
}
