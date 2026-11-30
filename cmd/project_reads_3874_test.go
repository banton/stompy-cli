package cmd

import (
	"encoding/json"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

const board3874Body = `{"total":1,"limit":20,"per_project_limit":20,"projects":[{"project":"alpha","address":"@alice/alpha","posts":[{"id":9007199254740993,"author_id":51,"agent_label":"Astra","author_name":null,"author_role":null,"author_kind":"agent","is_caller":false,"kind":"message","body":"hello\nworld","refs":[],"created_at":"2026-11-29T12:00:00Z","expires_at":"2026-12-01T12:00:00Z"}],"total":1,"has_more":true,"hint":"Narrow kinds"},{"project":"empty","address":"@bob/empty","posts":[],"total":0,"has_more":false}],"skipped_projects":[{"project":"private","code":"PROJECT_NOT_FOUND","message":"Project not found"}],"partial":true,"has_more_projects":true,"next_project_offset":20,"future":{"present":null}}`
const tickets3874Body = `{"total":2,"limit":20,"per_project_limit":20,"projects":[{"project":"alpha","address":"@alice/alpha","prefix":"A","tickets":[{"id":7,"display_id":"A-7","title":"Alpha","type":"bug","status":"parked","priority":"high","description":null}],"total":1,"match_total":4,"by_status":{"parked":4},"by_type":{"bug":4},"offset":3,"next_offset":4,"has_more":true,"url_template":"https://example.invalid/@alice/alpha/t/A-{id}"},{"project":"alpha","address":"@bob/alpha","prefix":"B","tickets":[{"id":7,"display_id":"B-7","title":"Beta","type":"task","status":"backlog","priority":"low"}],"total":1,"match_total":1,"by_status":{"backlog":1},"by_type":{"task":1},"offset":0,"next_offset":null,"has_more":false},{"project":"empty","address":"@alice/empty","prefix":"E","tickets":[],"total":0,"match_total":0,"by_status":{},"by_type":{},"offset":0,"next_offset":null,"has_more":false}],"skipped_projects":[{"project":"private","code":"PROJECT_NOT_FOUND","message":"Project not found"}],"partial":true,"has_more_projects":true,"next_project_offset":20}`

func defaults3874(t *testing.T) {
	t.Helper()
	old := viper.Get("default_project")
	viper.Set("default_project", "configured_wrong")
	t.Cleanup(func() { viper.Set("default_project", old) })
	t.Setenv("STOMPY_PROJECT", "environment_wrong")
}

func read3874(operation string) ([]string, string, string) {
	if operation == "board" {
		return []string{"board", "read"}, "/boards", board3874Body
	}
	return []string{"ticket", "list"}, "/tickets", tickets3874Body
}

func TestRead3874_Request(t *testing.T) {
	for _, operation := range []string{"board", "tickets"} {
		for _, scenario := range []string{"projects", "wildcard", "filters", "project-page", "repeated", "unicode"} {
			t.Run(operation+"/"+scenario, func(t *testing.T) {
				defaults3874(t)
				command, path, body := read3874(operation)
				args := append([]string{"-o", "json"}, command...)
				want := url.Values{"limit": {"20"}, "per_project_limit": {"20"}, "project_offset": {"0"}}
				if operation == "board" {
					want.Set("kinds", "status,message")
				} else {
					want.Set("offset", "0")
					want.Set("fields", "card")
					want.Set("include_archived", "false")
				}
				switch scenario {
				case "wildcard", "project-page":
					args = append(args, "-p", "*")
					want.Set("project", "*")
					if scenario == "project-page" {
						args = append(args, "--project-offset", "20")
						want.Set("project_offset", "20")
					}
				case "unicode":
					name := strings.Repeat("é", 1024)
					args = append(args, "--projects", name)
					want["projects"] = []string{name}
				case "repeated":
					args = append(args, "--projects", "alpha", "--projects", "@bob/alpha")
					want["projects"] = []string{"alpha", "@bob/alpha"}
				default:
					args = append(args, "--projects", "alpha,@bob/alpha")
					want["projects"] = []string{"alpha", "@bob/alpha"}
				}
				if scenario == "filters" {
					args = append(args, "--limit", "6", "--per-project-limit", "3")
					want.Set("limit", "6")
					want.Set("per_project_limit", "3")
					if operation == "board" {
						args = append(args, "--since", "2026-11-29T12:00:00Z", "--kinds", "message")
						want.Set("since", "2026-11-29T12:00:00Z")
						want.Set("kinds", "message")
					} else {
						args = append(args, "--type", "bug", "--status", "parked", "--priority", "high", "--assignee", "Astra", "--tags", "beta,agent", "--grep", "auth*", "--offset", "3", "--fields", "full", "--include-archived")
						for k, v := range map[string]string{"type": "bug", "status": "parked", "priority": "high", "assignee": "Astra", "tags": "beta,agent", "grep": "auth*", "offset": "3", "fields": "full", "include_archived": "true"} {
							want.Set(k, v)
						}
					}
				}
				_, requests, err := runCLI(t, replyJSON(200, body), args...)
				if err != nil || len(requests) != 1 || requests[0].method != http.MethodGet || requests[0].path != path || !reflect.DeepEqual(requests[0].query, want) {
					t.Fatalf("want one GET %s %v; requests=%+v err=%v", path, want, requests, err)
				}
			})
		}
	}
}

func TestRead3874_JSONPreservesEnvelope(t *testing.T) {
	for _, operation := range []string{"board", "tickets"} {
		t.Run(operation, func(t *testing.T) {
			defaults3874(t)
			command, _, body := read3874(operation)
			args := append([]string{"-o", "json", "-p", "*"}, command...)
			out, _, err := runCLI(t, replyJSON(200, body), args...)
			if err != nil {
				t.Fatal(err)
			}
			decode := func(text string) any {
				d := json.NewDecoder(strings.NewReader(text))
				d.UseNumber()
				var value any
				if err := d.Decode(&value); err != nil {
					t.Fatal(err, text)
				}
				return value
			}
			if !reflect.DeepEqual(decode(out), decode(body)) {
				t.Fatalf("group identities/counts/nulls/paging/large IDs lost: %s", out)
			}
		})
	}
}

func TestRead3874_TableShowsGroupsRefusalsAndPaging(t *testing.T) {
	for _, operation := range []string{"board", "tickets"} {
		t.Run(operation, func(t *testing.T) {
			defaults3874(t)
			command, _, body := read3874(operation)
			if operation == "board" {
				body = strings.Replace(body, "world", `\u001b[2J`, 1)
			} else {
				body = strings.Replace(body, "Alpha", `Alpha\u001b[2J`, 1)
			}
			args := append([]string{"-p", "*"}, command...)
			out, _, err := runCLI(t, replyJSON(200, body), args...)
			if err != nil {
				t.Fatal(err)
			}
			want := []string{"@alice/alpha", "empty", "private", "PROJECT_NOT_FOUND", "Project not found", "Partial", "--project-offset 20"}
			if operation == "board" {
				want = append(want, "9007199254740993", "hello\\n", "\\\\x1b", "0 posts", "more", "--kinds")
			} else {
				want = append(want, "A-7", "B-7", "@bob/alpha", "Alpha", "Beta", "\\\\x1b[2J", "0 tickets", "4 matches", "--offset 4")
			}
			for _, needle := range want {
				if !strings.Contains(out, needle) {
					t.Errorf("missing %q: %s", needle, out)
				}
			}
			// Renderer colours are trusted; the injected screen-clear sequence is not.
			if strings.Contains(out, "\x1b[2J") {
				t.Fatalf("untrusted terminal escape printed: %q", out)
			}
		})
	}
}

func TestRead3874_AllRefusedAndEmpty(t *testing.T) {
	for _, operation := range []string{"board", "tickets"} {
		for _, state := range []string{"refused", "empty"} {
			t.Run(operation+"/"+state, func(t *testing.T) {
				command, _, _ := read3874(operation)
				body := `{"total":0,"limit":20,"per_project_limit":20,"projects":[],"skipped_projects":[],"partial":false,"has_more_projects":false,"next_project_offset":null}`
				if state == "refused" {
					body = strings.Replace(body, `"skipped_projects":[],"partial":false`, `"skipped_projects":[{"project":"private","code":"PROJECT_NOT_FOUND","message":"Project not found"}],"partial":true`, 1)
				}
				out, requests, err := runCLI(t, replyJSON(200, body), append(command, "-p", "*")...)
				if err != nil || len(requests) != 1 || !strings.Contains(out, "Returned: 0") || (state == "refused" && (!strings.Contains(out, "private") || !strings.Contains(out, "Partial"))) {
					t.Fatalf("all-refused/empty envelope hidden: %q requests=%+v err=%v", out, requests, err)
				}
			})
		}
	}
}

func TestRead3874_YAMLPreservesEnvelope(t *testing.T) {
	for _, operation := range []string{"board", "tickets"} {
		t.Run(operation, func(t *testing.T) {
			command, _, body := read3874(operation)
			out, _, err := runCLI(t, replyJSON(200, body), append(command, "-p", "*", "-o", "yaml")...)
			if err != nil {
				t.Fatal(err)
			}
			var got, want any
			if err := yaml.Unmarshal([]byte(out), &got); err != nil {
				t.Fatal(err)
			}
			if err := yaml.Unmarshal([]byte(body), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("YAML envelope changed: %s", out)
			}
		})
	}
}
