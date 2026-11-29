"""Scope decisions remain wired while each named behavioral cut is tested."""

from pathlib import Path

import red_3849_sessions as driver


def cases(*labels: str) -> set[str]:
    return {"test_real_command_tree[" + label + "]" for label in labels}


if __name__ == "__main__":
    engine = driver.engine
    engine.ROOT = Path(__file__).resolve().parents[2]
    engine.TEST = "scripts/red/test_ticket_search_3913.py"
    engine.PREFIX = "scripts.red.test_ticket_search_3913::"
    engine.CONTROLS = {engine.PREFIX + case for case in cases("singular-control", "refusal-control")}
    scope = "cmd/ticket_search_scope.go"
    api = "internal/api/ticket_search_scope.go"
    engine.REVERTS = [
        ("implicit_search_uses_config_default", "cmd/ticket.go",
         'if !singular {',
         'if !singular && (scope.Project != "" || len(scope.Projects) != 0) {',
         cases("omitted", "project-page", "json", "table")),
        ("wildcard_treated_as_literal_project", scope,
         'singular := explicit && flagProject != "*"', 'singular := explicit', cases("wildcard")),
        ("explicit_list_dropped", api, 'params.Add("projects", project)', '_ = project', cases("explicit-list", "filters")),
        ("type_filter_dropped", api, 'params.Set("type", scope.Type)', '_ = scope.Type', cases("filters")),
        ("project_page_dropped", api, 'strconv.Itoa(scope.ProjectOffset)', 'strconv.Itoa(0)', cases("project-page")),
        ("mixed_selectors_admitted", scope, 'if explicit && list {', 'if false && explicit && list {', cases("invalid-mixed")),
        ("list_cap_removed", scope, 'len(projects) > 20', 'len(projects) > 21', cases("invalid-cap")),
        ("blank_selector_admitted", scope, 'if strings.TrimSpace(project) == "" ||', 'if false && strings.TrimSpace(project) == "" ||', cases("invalid-blank", "invalid-empty-member")),
        ("zero_total_admitted", scope, 'limit < 1 || limit > 100', 'limit < 0 || limit > 100', cases("invalid-zero-total")),
        ("total_cap_removed", scope, 'limit > 100', 'limit > 101', cases("invalid-total-cap")),
        ("zero_per_project_admitted", scope, 'perProject < 1 ||', 'perProject < 0 ||', cases("invalid-zero-per-project")),
        ("per_project_cap_removed", scope, 'perProject > 100', 'perProject > 101', cases("invalid-per-project-cap")),
        ("negative_page_admitted", scope, 'offset < 0 ||', 'offset < -1 ||', cases("invalid-negative-page")),
        ("page_cap_removed", scope, 'int64(offset) > 2147483647', 'int64(offset) > 2147483648', cases("invalid-page-cap")),
        ("explicit_page_admitted", scope, 'if offset != 0 && (list || singular) {', 'if false && offset != 0 && (list || singular) {', cases("invalid-explicit-page", "invalid-singular-page")),
        ("skipped_projects_discarded", scope, 'f := getFormatter()', 'response.SkippedProjects = nil\n\tf := getFormatter()', cases("json", "table")),
        ("empty_groups_discarded", scope, 'f := getFormatter()', 'response.Projects = response.Projects[:2]\n\tf := getFormatter()', cases("json", "table")),
        ("project_page_hidden", scope, 'f := getFormatter()', 'response.HasMoreProjects = false\n\tf := getFormatter()', cases("json", "table")),
    ]
    driver.run_reverts()
