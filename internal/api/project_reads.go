package api

import (
	"encoding/json"
	"net/url"
	"strconv"

	"gopkg.in/yaml.v3"
)

// ProjectReadScope is explicit; no client or configured project fills it in.
type ProjectReadScope struct {
	Project         string
	Projects        []string
	Limit           int
	PerProjectLimit int
	ProjectOffset   int
}

type ProjectReadTicket struct {
	TicketResponse
	DisplayID string `json:"display_id"`
}

type ProjectReadGroup struct {
	Project    string              `json:"project"`
	Address    string              `json:"address"`
	Prefix     string              `json:"prefix"`
	Posts      []BoardPost         `json:"posts"`
	Tickets    []ProjectReadTicket `json:"tickets"`
	Total      int                 `json:"total"`
	MatchTotal int                 `json:"match_total"`
	HasMore    bool                `json:"has_more"`
	NextOffset *int                `json:"next_offset"`
}

// Typed fields serve table rendering; structured output retains the original
// envelope, including unknown fields, compact omissions, nulls and large IDs.
type ProjectReadResponse struct {
	Total             int                    `json:"total"`
	Limit             int                    `json:"limit"`
	PerProjectLimit   int                    `json:"per_project_limit"`
	Projects          []ProjectReadGroup     `json:"projects"`
	SkippedProjects   []SkippedTicketProject `json:"skipped_projects"`
	Partial           bool                   `json:"partial"`
	HasMoreProjects   bool                   `json:"has_more_projects"`
	NextProjectOffset *int                   `json:"next_project_offset"`
	raw               json.RawMessage
}

func (r *ProjectReadResponse) UnmarshalJSON(data []byte) error {
	type decoded ProjectReadResponse
	var value decoded
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*r = ProjectReadResponse(value)
	r.raw = append(json.RawMessage(nil), data...)
	return nil
}

func (r ProjectReadResponse) MarshalJSON() ([]byte, error) {
	type decoded ProjectReadResponse
	if len(r.raw) != 0 {
		return r.raw, nil
	}
	return json.Marshal(decoded(r))
}

func (r ProjectReadResponse) MarshalYAML() (any, error) {
	data, err := r.MarshalJSON()
	if err != nil {
		return nil, err
	}
	var value any
	err = yaml.Unmarshal(data, &value)
	return value, err
}

func projectReadParams(scope ProjectReadScope) url.Values {
	params := url.Values{"limit": {strconv.Itoa(scope.Limit)},
		"per_project_limit": {strconv.Itoa(scope.PerProjectLimit)}, "project_offset": {strconv.Itoa(scope.ProjectOffset)}}
	if scope.Project != "" {
		params.Set("project", scope.Project)
	}
	for _, project := range scope.Projects {
		params.Add("projects", project)
	}
	return params
}

func (c *Client) ReadBoardScope(scope ProjectReadScope, since, kinds string) (*ProjectReadResponse, error) {
	params := projectReadParams(scope)
	if since != "" {
		params.Set("since", since)
	}
	params.Set("kinds", kinds)
	return c.readProjectScope("/boards", params)
}

type ProjectTicketListFilters struct {
	Type, Status, Priority, Assignee, Tags, Grep, Fields string
	Offset                                               int
	IncludeArchived                                      bool
}

func (c *Client) ListTicketScope(scope ProjectReadScope, filters ProjectTicketListFilters) (*ProjectReadResponse, error) {
	params := projectReadParams(scope)
	for key, value := range map[string]string{"type": filters.Type, "status": filters.Status,
		"priority": filters.Priority, "assignee": filters.Assignee, "tags": filters.Tags, "grep": filters.Grep} {
		if value != "" {
			params.Set(key, value)
		}
	}
	params.Set("fields", filters.Fields)
	params.Set("offset", strconv.Itoa(filters.Offset))
	params.Set("include_archived", strconv.FormatBool(filters.IncludeArchived))
	return c.readProjectScope("/tickets", params)
}

func (c *Client) readProjectScope(path string, params url.Values) (*ProjectReadResponse, error) {
	var response ProjectReadResponse
	if err := c.Get(path, params, &response); err != nil {
		return nil, err
	}
	return &response, nil
}
