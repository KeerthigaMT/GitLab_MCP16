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

func Deletev3projectsidmergerequestsmergerequestidnotesnoteidawardemojiawardidHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]any)
		if !ok {
			return mcp.NewToolResultError("Invalid arguments object"), nil
		}
		award_idVal, ok := args["award_id"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: award_id"), nil
		}
		award_id, ok := award_idVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: award_id"), nil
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
		note_idVal, ok := args["note_id"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: note_id"), nil
		}
		note_id, ok := note_idVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: note_id"), nil
		}
		url := fmt.Sprintf("%s/v3/projects/%s/merge_requests/%s/notes/%s/award_emoji/%s", cfg.BaseURL, award_id, id, merge_request_id, note_id)
		req, err := http.NewRequest("DELETE", url, nil)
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

func CreateDeletev3projectsidmergerequestsmergerequestidnotesnoteidawardemojiawardidTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("delete_v3_projects_id_merge_requests_merge_request_id_notes_note_id_award_emoji_award_id",
		mcp.WithDescription("Delete a +awardables+ award emoji"),
		mcp.WithString("award_id", mcp.Required(), mcp.Description("The ID of an award emoji")),
		mcp.WithString("id", mcp.Required(), mcp.Description("")),
		mcp.WithString("merge_request_id", mcp.Required(), mcp.Description("")),
		mcp.WithString("note_id", mcp.Required(), mcp.Description("")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    Deletev3projectsidmergerequestsmergerequestidnotesnoteidawardemojiawardidHandler(cfg),
	}
}
