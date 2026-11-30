package cmd

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/spf13/cobra"
	"github.com/stompy-ai/stompy-cli/internal/api"
)

func projectReadFlags(cmd *cobra.Command) {
	cmd.Flags().StringSlice("projects", nil, "Read 1 to 20 projects (comma-separated or repeated); excludes --project")
	cmd.Flags().Int("per-project-limit", 20, "Aggregate reads: maximum rows per project (1 to 100)")
	cmd.Flags().Int("project-offset", 0, "Page project discovery with explicit --project '*'")
}

// Unlike search, omitted board/list scope keeps getProject's legacy behavior.
func projectReadScope(cmd *cobra.Command) (api.ProjectReadScope, bool, error) {
	scope := api.ProjectReadScope{}
	fail := func(reason string) (api.ProjectReadScope, bool, error) {
		return scope, false, fmt.Errorf("invalid project read scope: %s", reason)
	}
	list := cmd.Flags().Changed("projects")
	explicit := cmd.Flags().Changed("project") || rootCmd.PersistentFlags().Changed("project") || flagProject != ""
	aggregate := list || (explicit && flagProject == "*")
	if !aggregate {
		if cmd.Flags().Changed("per-project-limit") || cmd.Flags().Changed("project-offset") {
			return fail("aggregate options require --projects or --project '*'")
		}
		return scope, false, nil
	}
	if explicit && list {
		return fail("pass --project or --projects, not both")
	}
	projects, _ := cmd.Flags().GetStringSlice("projects")
	if list && (len(projects) < 1 || len(projects) > 20) {
		return fail("--projects needs 1 to 20 names")
	}
	for _, name := range projects {
		if strings.TrimSpace(name) == "" || strings.ContainsRune(name, '\x00') || utf8.RuneCountInString(name) > 1024 || name == "*" {
			return fail("--projects needs nonblank names up to 1024 characters; use --project '*' for discovery")
		}
	}
	limit, _ := cmd.Flags().GetInt("limit")
	if !cmd.Flags().Changed("limit") {
		limit = 20
	}
	perProject, _ := cmd.Flags().GetInt("per-project-limit")
	page, _ := cmd.Flags().GetInt("project-offset")
	if limit < 1 || limit > 100 {
		return fail("--limit must be 1 to 100")
	}
	if perProject < 1 || perProject > 100 {
		return fail("--per-project-limit must be 1 to 100")
	}
	if page < 0 || int64(page) > 2147483647 {
		return fail("--project-offset must be 0 to 2147483647")
	}
	if page != 0 && list {
		return fail("--project-offset requires --project '*'")
	}
	return api.ProjectReadScope{Project: flagProject, Projects: projects, Limit: limit,
		PerProjectLimit: perProject, ProjectOffset: page}, true, nil
}
