package cmd

import (
	"fmt"
	"strconv"

	"github.com/stompy-ai/stompy-cli/internal/api"
)

func printProjectReads(response *api.ProjectReadResponse, board bool) {
	f := getFormatter()
	if !isTableOutput() {
		fmt.Print(f.FormatRaw(response))
		return
	}
	label := "tickets"
	if board {
		label = "posts"
	}
	for _, group := range response.Projects {
		address := group.Address
		if address == "" {
			address = group.Project
		}
		fmt.Printf("\n%q (%d %s)\n", address, group.Total, label)
		if board {
			for _, post := range group.Posts {
				printBoardPost(post)
			}
			if group.HasMore {
				fmt.Println("Bounded page: more live posts; increase limits or narrow --kinds. --since selects newer posts.")
			}
			continue
		}
		var rows [][]string
		for _, ticket := range group.Tickets {
			id := ticket.DisplayID
			if id == "" {
				id = fmt.Sprintf("%s-%d", group.Prefix, ticket.ID)
			}
			rows = append(rows, []string{strconv.Quote(id), strconv.Quote(ticket.Type), strconv.Quote(ticket.Status),
				strconv.Quote(ticket.Priority), strconv.Quote(ticket.Title)})
		}
		fmt.Print(f.FormatTable([]string{"ID", "TYPE", "STATUS", "PRIORITY", "TITLE"}, rows))
		fmt.Printf("%d returned of %d matches\n", group.Total, group.MatchTotal)
		if group.HasMore && group.NextOffset != nil {
			fmt.Printf("More tickets in %q: select that project with --offset %d\n", address, *group.NextOffset)
		}
	}
	for _, skipped := range response.SkippedProjects {
		fmt.Printf("Skipped %q [%q]: %q\n", skipped.Project, skipped.Code, skipped.Message)
	}
	if response.Partial {
		fmt.Println("Partial read: one or more projects were refused or could not be read.")
	}
	if response.HasMoreProjects && response.NextProjectOffset != nil {
		fmt.Printf("More projects: repeat with --project '*' --project-offset %d\n", *response.NextProjectOffset)
	}
	fmt.Printf("\nReturned: %d %s\n", response.Total, label)
}
