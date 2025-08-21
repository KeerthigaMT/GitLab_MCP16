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

func Getv3groupsidprojectsHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
		queryParams := make([]string, 0)
		if val, ok := args["archived"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("archived=%v", val))
		}
		if val, ok := args["visibility"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("visibility=%v", val))
		}
		if val, ok := args["search"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("search=%v", val))
		}
		if val, ok := args["order_by"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("order_by=%v", val))
		}
		if val, ok := args["sort"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("sort=%v", val))
		}
		if val, ok := args["simple"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("simple=%v", val))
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
		url := fmt.Sprintf("%s/v3/groups/%s/projects%s", cfg.BaseURL, id, queryString)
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

func CreateGetv3groupsidprojectsTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("get_v3_groups_id_projects",
		mcp.WithDescription("Get a list of projects in this group."),
		mcp.WithString("id", mcp.Required(), mcp.Description("The ID of a group")),
		mcp.WithString("archived", mcp.Description("Limit by archived status")),
		mcp.WithString("visibility", mcp.Description("Limit by visibility")),
		mcp.WithString("search", mcp.Description("Return list of authorized projects matching the search criteria")),
		mcp.WithString("order_by", mcp.Description("Return projects ordered by field")),
		mcp.WithString("sort", mcp.Description("Return projects sorted in ascending and descending order")),
		mcp.WithString("simple", mcp.Description("Return only the ID, URL, name, and path of each project")),
		mcp.WithString("page", mcp.Description("Current page number")),
		mcp.WithString("per_page", mcp.Description("Number of items per page")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    Getv3groupsidprojectsHandler(cfg),
	}
}
