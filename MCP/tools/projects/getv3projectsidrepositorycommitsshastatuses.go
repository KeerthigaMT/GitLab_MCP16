package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/gitlab/mcp-server/config"
	"github.com/gitlab/mcp-server/models"
	"github.com/mark3labs/mcp-go/mcp"
)

func Getv3projectsidrepositorycommitsshastatusesHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
		queryParams := make([]string, 0)
		if val, ok := args["ref"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("ref=%v", val))
		}
		if val, ok := args["stage"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("stage=%v", val))
		}
		if val, ok := args["name"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("name=%v", val))
		}
		if val, ok := args["all"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("all=%v", val))
		}
		if val, ok := args["page"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("page=%v", val))
		}
		if val, ok := args["per_page"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("per_page=%v", val))
		}
		queryString := ""
		if len(queryParams) > 0 {
			queryString = "?" + strings.Join(queryParams, "&")
		}
		url := fmt.Sprintf("%s/v3/projects/%s/repository/commits/%s/statuses%s", cfg.BaseURL, id, sha, queryString)
		req, err := http.NewRequest("GET", url, nil)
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

func CreateGetv3projectsidrepositorycommitsshastatusesTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("get_v3_projects_id_repository_commits_sha_statuses",
		mcp.WithDescription("Get a commit's statuses"),
		mcp.WithString("id", mcp.Required(), mcp.Description("The ID of a project")),
		mcp.WithString("sha", mcp.Required(), mcp.Description("The commit hash")),
		mcp.WithString("ref", mcp.Description("The ref")),
		mcp.WithString("stage", mcp.Description("The stage")),
		mcp.WithString("name", mcp.Description("The name")),
		mcp.WithString("all", mcp.Description("Show all statuses, default: false")),
		mcp.WithString("page", mcp.Description("Current page number")),
		mcp.WithString("per_page", mcp.Description("Number of items per page")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    Getv3projectsidrepositorycommitsshastatusesHandler(cfg),
	}
}
