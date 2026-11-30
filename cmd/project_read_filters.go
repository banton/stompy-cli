package cmd

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/spf13/cobra"
	"github.com/stompy-ai/stompy-cli/internal/api"
)

func projectListFilters(cmd *cobra.Command, aggregate bool) (api.ProjectTicketListFilters, error) {
	f := api.ProjectTicketListFilters{}
	if !aggregate {
		for _, flag := range []string{"tags", "grep", "include-archived", "fields"} {
			if cmd.Flags().Changed(flag) {
				return f, fmt.Errorf("invalid project read scope: --%s requires --projects or --project '*'", flag)
			}
		}
		return f, nil
	}
	f.Type, _ = cmd.Flags().GetString("type")
	f.Status, _ = cmd.Flags().GetString("status")
	f.Priority, _ = cmd.Flags().GetString("priority")
	f.Assignee, _ = cmd.Flags().GetString("assignee")
	f.Tags, _ = cmd.Flags().GetString("tags")
	f.Grep, _ = cmd.Flags().GetString("grep")
	f.Fields, _ = cmd.Flags().GetString("fields")
	f.Offset, _ = cmd.Flags().GetInt("offset")
	f.IncludeArchived, _ = cmd.Flags().GetBool("include-archived")
	if !oneOf(f.Type, "", "task", "bug", "feature", "decision") {
		return f, fmt.Errorf("invalid project read scope: unknown ticket type")
	}
	if !oneOf(f.Priority, "", "urgent", "high", "medium", "low", "none") {
		return f, fmt.Errorf("invalid project read scope: unknown priority")
	}
	if !oneOf(f.Fields, "card", "full") {
		return f, fmt.Errorf("invalid project read scope: --fields must be card or full")
	}
	if f.Offset < 0 || int64(f.Offset) > 2147483647 {
		return f, fmt.Errorf("invalid project read scope: --offset must be 0 to 2147483647")
	}
	if utf8.RuneCountInString(f.Grep) > 200 {
		return f, fmt.Errorf("invalid project read scope: --grep must be at most 200 characters")
	}
	return f, nil
}

func oneOf(value string, values ...string) bool {
	for _, candidate := range values {
		if value == candidate {
			return true
		}
	}
	return false
}

func readBoardGroups(cmd *cobra.Command, scope api.ProjectReadScope) error {
	since, _ := cmd.Flags().GetString("since")
	if since != "" {
		if _, err := time.Parse(time.RFC3339, since); err != nil {
			return fmt.Errorf("--since must be an RFC3339 timestamp: %w", err)
		}
	}
	kinds, _ := cmd.Flags().GetString("kinds")
	for _, kind := range strings.Split(kinds, ",") {
		if !oneOf(kind, "status", "message") {
			return fmt.Errorf("--kinds accepts comma-separated status,message")
		}
	}
	response, err := apiClient.ReadBoardScope(scope, since, kinds)
	if err != nil {
		return err
	}
	printProjectReads(response, true)
	return nil
}
