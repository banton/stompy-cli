package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/stompy-ai/stompy-cli/internal/api"
)

// searchScope never consults config, repository markers or STOMPY_PROJECT.
// An omitted selector means all readable projects, even with a configured default.
func searchScope(cmd *cobra.Command) (api.TicketSearchScope, bool, error) {
	projects, _ := cmd.Flags().GetStringSlice("projects")
	limit, _ := cmd.Flags().GetInt("limit")
	perProject, _ := cmd.Flags().GetInt("per-project-limit")
	offset, _ := cmd.Flags().GetInt("project-offset")
	kind, _ := cmd.Flags().GetString("type")
	status, _ := cmd.Flags().GetString("status")
	explicit := rootCmd.PersistentFlags().Changed("project") || flagProject != ""
	list := cmd.Flags().Changed("projects")
	singular := explicit && flagProject != "*"
	fail := func(reason string) (api.TicketSearchScope, bool, error) {
		return api.TicketSearchScope{}, false, fmt.Errorf("invalid search scope: %s", reason)
	}
	if explicit && list {
		return fail("pass --project or --projects, not both")
	}
	if list && (len(projects) < 1 || len(projects) > 20) {
		return fail("--projects needs 1 to 20 project names")
	}
	selectors := projects
	if explicit {
		selectors = []string{flagProject}
	}
	for _, project := range selectors {
		if strings.TrimSpace(project) == "" || strings.ContainsRune(project, '\x00') || len(project) > 1024 {
			return fail("project names must be nonblank and at most 1024 characters")
		}
	}
	if !singular && !cmd.Flags().Changed("limit") {
		limit = 20
	}
	if (cmd.Flags().Changed("limit") || !singular) && (limit < 1 || limit > 100) {
		return fail("--limit must be 1 to 100")
	}
	if perProject < 1 || perProject > 100 {
		return fail("--per-project-limit must be 1 to 100")
	}
	if offset < 0 || int64(offset) > 2147483647 {
		return fail("--project-offset must be 0 to 2147483647")
	}
	if offset != 0 && (list || singular) {
		return fail("--project-offset pages all-project searches only")
	}
	if singular && cmd.Flags().Changed("per-project-limit") {
		return fail("--per-project-limit is for multi-project searches")
	}
	return api.TicketSearchScope{Project: flagProject, Projects: projects, Type: kind, Status: status,
		Limit: limit, PerProjectLimit: perProject, ProjectOffset: offset}, singular, nil
}

func searchTicketGroups(query string, scope api.TicketSearchScope) error {
	response, err := apiClient.SearchTicketScope(query, scope)
	if err != nil {
		return err
	}
	f := getFormatter()
	if !isTableOutput() {
		fmt.Print(f.FormatRaw(response))
		return nil
	}
	for _, group := range response.Projects {
		fmt.Printf("\n%s (%d tickets)\n", group.Address, group.Total)
		var rows [][]string
		for _, ticket := range group.Tickets {
			id, _ := ticket["display_id"].(string)
			if id == "" {
				id = fmt.Sprintf("%s-%v", group.Prefix, ticket["id"])
			}
			rows = append(rows, []string{id, fmt.Sprint(ticket["type"]), fmt.Sprint(ticket["status"]),
				fmt.Sprint(ticket["priority"]), fmt.Sprint(ticket["title"])})
		}
		fmt.Print(f.FormatTable([]string{"ID", "TYPE", "STATUS", "PRIORITY", "TITLE"}, rows))
		if group.HasMore {
			fmt.Println("Bounded results: more matches in this project.")
		}
	}
	for _, skipped := range response.SkippedProjects {
		fmt.Printf("Skipped %s [%s]: %s\n", skipped.Project, skipped.Code, skipped.Message)
	}
	if response.Partial {
		fmt.Println("Partial search: one or more projects could not be searched.")
	}
	if response.HasMoreProjects && response.NextProjectOffset != nil {
		fmt.Printf("More projects: repeat with --project-offset %d\n", *response.NextProjectOffset)
	}
	fmt.Printf("\nFound: %d tickets\n", response.Total)
	return nil
}
