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

func Putv3applicationsettingsHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		url := fmt.Sprintf("%s/v3/application/settings", cfg.BaseURL)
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

func CreatePutv3applicationsettingsTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("put_v3_application_settings",
		mcp.WithDescription("Modify application settings"),
		mcp.WithString("default_branch_protection", mcp.Description("Determine if developers can push to master")),
		mcp.WithString("default_project_visibility", mcp.Description("The default project visibility")),
		mcp.WithString("default_snippet_visibility", mcp.Description("The default snippet visibility")),
		mcp.WithString("default_group_visibility", mcp.Description("The default group visibility")),
		mcp.WithString("restricted_visibility_levels", mcp.Description("Selected levels cannot be used by non-admin users for projects or snippets. If the public level is restricted, user profiles are only visible to logged in users.")),
		mcp.WithString("import_sources", mcp.Description("Enabled sources for code import during project creation. OmniAuth must be configured for GitHub, Bitbucket, and GitLab.com")),
		mcp.WithString("disabled_oauth_sign_in_sources", mcp.Description("Disable certain OAuth sign-in sources")),
		mcp.WithString("enabled_git_access_protocol", mcp.Description("Allow only the selected protocols to be used for Git access.")),
		mcp.WithString("gravatar_enabled", mcp.Description("Flag indicating if the Gravatar service is enabled")),
		mcp.WithString("default_projects_limit", mcp.Description("The maximum number of personal projects")),
		mcp.WithString("max_attachment_size", mcp.Description("Maximum attachment size in MB")),
		mcp.WithString("session_expire_delay", mcp.Description("Session duration in minutes. GitLab restart is required to apply changes.")),
		mcp.WithString("user_oauth_applications", mcp.Description("Allow users to register any application to use GitLab as an OAuth provider")),
		mcp.WithString("user_default_external", mcp.Description("Newly registered users will by default be external")),
		mcp.WithString("signup_enabled", mcp.Description("Flag indicating if sign up is enabled")),
		mcp.WithString("send_user_confirmation_email", mcp.Description("Send confirmation email on sign-up")),
		mcp.WithString("domain_whitelist", mcp.Description("ONLY users with e-mail addresses that match these domain(s) will be able to sign-up. Wildcards allowed. Use separate lines for multiple entries. Ex: domain.com, *.domain.com")),
		mcp.WithString("domain_blacklist_enabled", mcp.Description("Enable domain blacklist for sign ups")),
		mcp.WithString("domain_blacklist", mcp.Required(), mcp.Description("Users with e-mail addresses that match these domain(s) will NOT be able to sign-up. Wildcards allowed. Use separate lines for multiple entries. Ex: domain.com, *.domain.com")),
		mcp.WithString("after_sign_up_text", mcp.Description("Text shown after sign up")),
		mcp.WithString("signin_enabled", mcp.Description("Flag indicating if sign in is enabled")),
		mcp.WithString("require_two_factor_authentication", mcp.Description("Require all users to setup Two-factor authentication")),
		mcp.WithString("two_factor_grace_period", mcp.Required(), mcp.Description("Amount of time (in hours) that users are allowed to skip forced configuration of two-factor authentication")),
		mcp.WithString("home_page_url", mcp.Description("We will redirect non-logged in users to this page")),
		mcp.WithString("after_sign_out_path", mcp.Description("We will redirect users to this page after they sign out")),
		mcp.WithString("sign_in_text", mcp.Description("The sign in text of the GitLab application")),
		mcp.WithString("help_page_text", mcp.Description("Custom text displayed on the help page")),
		mcp.WithString("shared_runners_enabled", mcp.Description("Enable shared runners for new projects")),
		mcp.WithString("shared_runners_text", mcp.Required(), mcp.Description("Shared runners text ")),
		mcp.WithString("max_artifacts_size", mcp.Description("Set the maximum file size each build's artifacts can have")),
		mcp.WithString("container_registry_token_expire_delay", mcp.Description("Authorization token duration (minutes)")),
		mcp.WithString("metrics_enabled", mcp.Description("Enable the InfluxDB metrics")),
		mcp.WithString("metrics_host", mcp.Required(), mcp.Description("The InfluxDB host")),
		mcp.WithString("metrics_port", mcp.Required(), mcp.Description("The UDP port to use for connecting to InfluxDB")),
		mcp.WithString("metrics_pool_size", mcp.Required(), mcp.Description("The amount of InfluxDB connections to open")),
		mcp.WithString("metrics_timeout", mcp.Required(), mcp.Description("The amount of seconds after which an InfluxDB connection will time out")),
		mcp.WithString("metrics_method_call_threshold", mcp.Required(), mcp.Description("A method call is only tracked when it takes longer to complete than the given amount of milliseconds.")),
		mcp.WithString("metrics_sample_interval", mcp.Required(), mcp.Description("The sampling interval in seconds")),
		mcp.WithString("metrics_packet_size", mcp.Required(), mcp.Description("The amount of points to store in a single UDP packet")),
		mcp.WithString("sidekiq_throttling_enabled", mcp.Description("Enable Sidekiq Job Throttling")),
		mcp.WithString("sidekiq_throttling_queus", mcp.Required(), mcp.Description("Choose which queues you wish to throttle")),
		mcp.WithString("sidekiq_throttling_factor", mcp.Required(), mcp.Description("The factor by which the queues should be throttled. A value between 0.0 and 1.0, exclusive.")),
		mcp.WithString("recaptcha_enabled", mcp.Description("Helps prevent bots from creating accounts")),
		mcp.WithString("recaptcha_site_key", mcp.Required(), mcp.Description("Generate site key at http://www.google.com/recaptcha")),
		mcp.WithString("recaptcha_private_key", mcp.Required(), mcp.Description("Generate private key at http://www.google.com/recaptcha")),
		mcp.WithString("akismet_enabled", mcp.Description("Helps prevent bots from creating issues")),
		mcp.WithString("akismet_api_key", mcp.Required(), mcp.Description("Generate API key at http://www.akismet.com")),
		mcp.WithString("admin_notification_email", mcp.Description("Abuse reports will be sent to this address if it is set. Abuse reports are always available in the admin area.")),
		mcp.WithString("sentry_enabled", mcp.Description("Sentry is an error reporting and logging tool which is currently not shipped with GitLab, get it here: https://getsentry.com")),
		mcp.WithString("sentry_dsn", mcp.Required(), mcp.Description("Sentry Data Source Name")),
		mcp.WithString("repository_storage", mcp.Description("Storage paths for new projects")),
		mcp.WithString("repository_checks_enabled", mcp.Description("GitLab will periodically run 'git fsck' in all project and wiki repositories to look for silent disk corruption issues.")),
		mcp.WithString("koding_enabled", mcp.Description("Enable Koding")),
		mcp.WithString("koding_url", mcp.Required(), mcp.Description("The Koding team URL")),
		mcp.WithString("plantuml_enabled", mcp.Description("Enable PlantUML")),
		mcp.WithString("plantuml_url", mcp.Required(), mcp.Description("The PlantUML server URL")),
		mcp.WithString("version_check_enabled", mcp.Description("Let GitLab inform you when an update is available.")),
		mcp.WithString("email_author_in_body", mcp.Description("Some email servers do not support overriding the email sender name. Enable this option to include the name of the author of the issue, merge request or comment in the email body instead.")),
		mcp.WithString("html_emails_enabled", mcp.Description("By default GitLab sends emails in HTML and plain text formats so mail clients can choose what format to use. Disable this option if you only want to send emails in plain text format.")),
		mcp.WithString("housekeeping_enabled", mcp.Description("Enable automatic repository housekeeping (git repack, git gc)")),
		mcp.WithString("housekeeping_bitmaps_enabled", mcp.Required(), mcp.Description("Creating pack file bitmaps makes housekeeping take a little longer but bitmaps should accelerate 'git clone' performance.")),
		mcp.WithString("housekeeping_incremental_repack_period", mcp.Required(), mcp.Description("Number of Git pushes after which an incremental 'git repack' is run.")),
		mcp.WithString("housekeeping_full_repack_period", mcp.Required(), mcp.Description("Number of Git pushes after which a full 'git repack' is run.")),
		mcp.WithString("housekeeping_gc_period", mcp.Required(), mcp.Description("Number of Git pushes after which 'git gc' is run.")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    Putv3applicationsettingsHandler(cfg),
	}
}
