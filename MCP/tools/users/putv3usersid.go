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

func Putv3usersidHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
		url := fmt.Sprintf("%s/v3/users/%s", cfg.BaseURL, id)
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

func CreatePutv3usersidTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("put_v3_users_id",
		mcp.WithDescription("Update a user. Available only for admins."),
		mcp.WithString("id", mcp.Required(), mcp.Description("The ID of the user")),
		mcp.WithString("email", mcp.Description("The email of the user")),
		mcp.WithString("password", mcp.Description("The password of the new user")),
		mcp.WithString("name", mcp.Description("The name of the user")),
		mcp.WithString("username", mcp.Description("The username of the user")),
		mcp.WithString("skype", mcp.Description("The Skype username")),
		mcp.WithString("linkedin", mcp.Description("The LinkedIn username")),
		mcp.WithString("twitter", mcp.Description("The Twitter username")),
		mcp.WithString("website_url", mcp.Description("The website of the user")),
		mcp.WithString("organization", mcp.Description("The organization of the user")),
		mcp.WithString("projects_limit", mcp.Description("The number of projects a user can create")),
		mcp.WithString("extern_uid", mcp.Description("The external authentication provider UID")),
		mcp.WithString("provider", mcp.Description("The external provider")),
		mcp.WithString("bio", mcp.Description("The biography of the user")),
		mcp.WithString("location", mcp.Description("The location of the user")),
		mcp.WithString("admin", mcp.Description("Flag indicating the user is an administrator")),
		mcp.WithString("can_create_group", mcp.Description("Flag indicating the user can create groups")),
		mcp.WithString("confirm", mcp.Description("Flag indicating the account needs to be confirmed")),
		mcp.WithString("external", mcp.Description("Flag indicating the user is an external user")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    Putv3usersidHandler(cfg),
	}
}
