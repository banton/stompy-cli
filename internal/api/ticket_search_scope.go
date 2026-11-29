package api

import (
	"net/url"
	"strconv"
)

// TicketSearchScope is deliberately independent of the CLI's default project.
type TicketSearchScope struct {
	Project         string
	Projects        []string
	Type            string
	Status          string
	Limit           int
	PerProjectLimit int
	ProjectOffset   int
}

type ProjectTicketMatches struct {
	Project     string           `json:"project"`
	Address     string           `json:"address"`
	Prefix      string           `json:"prefix"`
	Tickets     []map[string]any `json:"tickets"`
	Total       int              `json:"total"`
	HasMore     bool             `json:"has_more"`
	URLTemplate string           `json:"url_template,omitempty"`
}

type SkippedTicketProject struct {
	Project string `json:"project"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ScopedTicketSearchResponse struct {
	Query             string                 `json:"query"`
	Total             int                    `json:"total"`
	Limit             int                    `json:"limit"`
	PerProjectLimit   int                    `json:"per_project_limit"`
	Projects          []ProjectTicketMatches `json:"projects"`
	SkippedProjects   []SkippedTicketProject `json:"skipped_projects"`
	Partial           bool                   `json:"partial"`
	HasMoreProjects   bool                   `json:"has_more_projects"`
	NextProjectOffset *int                   `json:"next_project_offset"`
}

func (c *Client) SearchTicketScope(query string, scope TicketSearchScope) (*ScopedTicketSearchResponse, error) {
	params := url.Values{"query": {query}, "limit": {strconv.Itoa(scope.Limit)},
		"per_project_limit": {strconv.Itoa(scope.PerProjectLimit)}, "project_offset": {strconv.Itoa(scope.ProjectOffset)}}
	if scope.Project != "" {
		params.Set("project", scope.Project)
	}
	for _, project := range scope.Projects {
		params.Add("projects", project)
	}
	if scope.Type != "" {
		params.Set("type", scope.Type)
	}
	if scope.Status != "" {
		params.Set("status", scope.Status)
	}
	var response ScopedTicketSearchResponse
	if err := c.Get("/tickets/search", params, &response); err != nil {
		return nil, err
	}
	return &response, nil
}
