package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/stompy-ai/stompy-cli/internal/output"
)

var contextRecallCmd = &cobra.Command{
	Use:   "recall <topic>",
	Short: "Recall (read) a context",
	Long: `Recall (read) a context. Accepts deeplink syntax:

  stompy context recall project/topic
  stompy context recall _global/topic
  stompy context recall project/topic@v1.0
  stompy context recall plain-topic@v2`,
	Args: exactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		versionFlag, _ := cmd.Flags().GetString("version")
		project, topic, versionRef, err := resolveTopicRef(args[0])
		if err != nil {
			return err
		}

		// --version flag takes precedence over @version suffix in deeplink
		version := versionFlag
		if version == "" {
			version = versionRef
		}

		resp, err := apiClient.GetContext(project, topic, version)
		if err != nil {
			return err
		}

		// STOMPY-2724: -o json/yaml is the API object, state and review date included.
		if !isTableOutput() {
			fmt.Print(getFormatter().FormatRaw(resp.Raw))
			return nil
		}

		f := getFormatter()
		fields := []output.KeyValue{
			{Key: "Topic", Value: resp.Topic},
			{Key: "Version", Value: resp.Version},
			{Key: "Priority", Value: resp.Priority},
		}
		if len(resp.Tags) > 0 {
			fields = append(fields, output.KeyValue{Key: "Tags", Value: strings.Join(resp.Tags, ", ")})
		}
		// Active (and "an older server did not say") render nothing: zero
		// lines on the common path, exactly like the MCP header.
		if resp.Lifecycle != "" && resp.Lifecycle != "active" {
			fields = append(fields, output.KeyValue{Key: "Lifecycle", Value: resp.LifecycleLabel()})
		}
		fields = append(fields, output.KeyValue{Key: "Content", Value: resp.Content})

		fmt.Print(f.FormatSingle(fields))
		return nil
	},
}

var contextListCmd = &cobra.Command{
	Use:   "list",
	Short: "List contexts",
	RunE: func(cmd *cobra.Command, args []string) error {
		project, err := getProject()
		if err != nil {
			return err
		}

		priority, _ := cmd.Flags().GetString("priority")
		tags, _ := cmd.Flags().GetString("tags")
		limit, _ := cmd.Flags().GetInt("limit")
		offset, _ := cmd.Flags().GetInt("offset")
		fresh, _ := cmd.Flags().GetBool("fresh")

		if fresh {
			apiClient.NoCache = true
		}

		resp, err := apiClient.ListContexts(project, priority, tags, limit, offset)
		if err != nil {
			return err
		}

		if !isTableOutput() {
			fmt.Print(getFormatter().FormatRaw(resp.Raw))
			return nil
		}

		f := getFormatter()
		headers := []string{"ID", "TOPIC", "VERSION", "PRIORITY", "LIFECYCLE", "REVIEW", "TAGS", "ACCESS COUNT"}
		var rows [][]string
		for _, c := range resp.Contexts {
			rows = append(rows, []string{
				fmt.Sprintf("%d", c.ID),
				c.Topic,
				c.Version,
				c.Priority,
				dashIfEmpty(c.Lifecycle),
				dashIfEmpty(c.ReviewAfter),
				strings.Join(c.Tags, ", "),
				fmt.Sprintf("%d", c.AccessCount),
			})
		}

		fmt.Print(f.FormatTable(headers, rows))
		if isTableOutput() {
			fmt.Printf("\nTotal: %d contexts\n", resp.Total)
		}
		return nil
	},
}

// dashIfEmpty keeps a column cell visible when the server did not say (an
// older server sends no lifecycle fields).
func dashIfEmpty(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
