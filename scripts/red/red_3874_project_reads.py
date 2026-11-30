"""Exact named decision reverts over the real Cobra tree and loopback HTTP."""

import argparse
import hashlib
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

from defusedxml import ElementTree as ET

from test_project_reads_3874 import CASES, OPERATIONS

ROOT = Path(__file__).resolve().parents[2]
TEST = "scripts/red/test_project_reads_3874.py"
PREFIX = "scripts.red.test_project_reads_3874::test_real_command_tree["
SCOPE = "cmd/project_read_scope.go"
API = "internal/api/project_reads.go"
FILTER = "cmd/project_read_filters.go"
OUTPUT = "cmd/project_read_output.go"
CONTROLS = {label for label in CASES if label.startswith("control-")}


def both(prefix, *cases):
    return {f"{prefix}-{op}" + (f"-{case}" if case else "")
            for op in OPERATIONS for case in (cases or ("",))}


def cuts():
    return [
        ("aggregate_uses_legacy_default", SCOPE, "if !aggregate {", "if !aggregate || aggregate {",
         both("request", "projects", "wildcard")),
        ("wildcard_is_literal_project", SCOPE,
         'aggregate := list || (explicit && flagProject == "*")', 'aggregate := list',
         both("request", "wildcard", "project-page")),
        ("explicit_projects_dropped", API, 'params.Add("projects", project)', '_ = project',
         both("request", "projects", "filters", "repeated", "unicode")),
        ("aggregate_default_is_legacy_zero", SCOPE, "limit = 20", "limit = 0",
         both("request", "projects", "wildcard")),
        ("per_project_budget_ignored", API, "strconv.Itoa(scope.PerProjectLimit)", "strconv.Itoa(20)",
         both("request", "filters")),
        ("discovery_page_ignored", API, "strconv.Itoa(scope.ProjectOffset)", "strconv.Itoa(0)",
         both("request", "project-page")),
        ("ticket_offset_ignored", API, "strconv.Itoa(filters.Offset)", "strconv.Itoa(0)",
         {"request-tickets-filters"}),
        ("archive_filter_ignored", API, "strconv.FormatBool(filters.IncludeArchived)", "strconv.FormatBool(false)",
         {"request-tickets-filters"}),
        ("glob_filter_ignored", API, '"grep": filters.Grep', '"grep": ""', {"request-tickets-filters"}),
        ("mixed_scope_admitted", SCOPE, "if explicit && list {", "if false && explicit && list {",
         both("invalid", "mixed")),
        ("empty_list_admitted", SCOPE, "len(projects) < 1", "len(projects) < 0", both("invalid", "empty")),
        ("project_cap_removed", SCOPE, "len(projects) > 20", "len(projects) > 21", both("invalid", "cap")),
        ("blank_members_admitted", SCOPE, 'strings.TrimSpace(name) == ""', 'false',
         both("invalid", "blank", "empty-member")),
        ("wildcard_member_admitted", SCOPE, '|| name == "*"', '|| false', both("invalid", "wildcard-member")),
        ("overlong_member_admitted", SCOPE, "utf8.RuneCountInString(name) > 1024",
         "utf8.RuneCountInString(name) > 1025", both("invalid", "long")),
        ("zero_total_admitted", SCOPE, "limit < 1", "limit < 0", both("invalid", "zero-total")),
        ("total_cap_removed", SCOPE, "limit > 100", "limit > 101", both("invalid", "total-cap")),
        ("zero_per_project_admitted", SCOPE, "perProject < 1", "perProject < 0", both("invalid", "zero-per-project")),
        ("per_project_cap_removed", SCOPE, "perProject > 100", "perProject > 101", both("invalid", "per-project-cap")),
        ("negative_project_page_admitted", SCOPE, "page < 0", "page < -1", both("invalid", "negative-page")),
        ("project_page_cap_removed", SCOPE, "int64(page) > 2147483647", "int64(page) > 2147483648",
         both("invalid", "page-cap")),
        ("explicit_list_page_admitted", SCOPE, "if page != 0 && list {", "if false && page != 0 && list {",
         both("invalid", "explicit-page")),
        ("unselected_options_admitted", SCOPE,
         'if cmd.Flags().Changed("per-project-limit") || cmd.Flags().Changed("project-offset") {',
         'if false && (cmd.Flags().Changed("per-project-limit") || cmd.Flags().Changed("project-offset")) {',
         both("invalid", "unselected-budget", "unselected-page", "singular-budget", "singular-page")),
        ("invalid_projection_admitted", FILTER,
         'if !oneOf(f.Fields, "card", "full") {', 'if false && !oneOf(f.Fields, "card", "full") {',
         {"filter-tickets-fields"}),
        ("overlong_glob_admitted", FILTER, "utf8.RuneCountInString(f.Grep) > 200",
         "utf8.RuneCountInString(f.Grep) > 201", {"filter-tickets-grep"}),
        ("negative_ticket_offset_admitted", FILTER, "f.Offset < 0", "f.Offset < -1",
         {"filter-tickets-offset-negative"}),
        ("ticket_offset_cap_removed", FILTER, "int64(f.Offset) > 2147483647", "int64(f.Offset) > 2147483648",
         {"filter-tickets-offset-cap"}),
        ("invalid_kinds_admitted", FILTER, 'if !oneOf(kind, "status", "message") {',
         'if false && !oneOf(kind, "status", "message") {', {"filter-board-kinds"}),
        ("lossy_structured_output", API, "if len(r.raw) != 0 {", "if false && len(r.raw) != 0 {",
         both("json") | both("yaml")),
        ("empty_groups_hidden", OUTPUT, "for _, group := range response.Projects {",
         "for _, group := range response.Projects {\n if group.Total == 0 { continue }", both("table")),
        ("refusals_hidden", OUTPUT, "for _, skipped := range response.SkippedProjects {",
         "for _, skipped := range response.SkippedProjects[:0] {", both("table")),
        ("discovery_continuation_hidden", OUTPUT,
         "if response.HasMoreProjects && response.NextProjectOffset != nil {",
         "if false && response.HasMoreProjects && response.NextProjectOffset != nil {", both("table")),
        ("group_offset_skips_a_row", OUTPUT, "*group.NextOffset)", "*group.NextOffset+1)", {"table-tickets"}),
        ("match_count_is_returned_count", OUTPUT, "group.Total, group.MatchTotal)", "group.Total, group.Total)",
         {"table-tickets"}),
        ("ticket_display_identity_overwritten", OUTPUT, "id := ticket.DisplayID", 'id := "WRONG"', {"table-tickets"}),
        ("renderer_colour_mistaken_for_injected_escape", "cmd/project_reads_3874_test.go",
         'strings.Contains(out, "\\x1b[2J")', 'strings.Contains(out, "\\x1b")', {"table-tickets"}),
    ]


def api(source):
    return (re.findall(r"(?m)^func [^{]+", source), re.findall(r"(?ms)^import \(.*?^\)", source))


def run(repo, proof, label, selected, expected):
    report = proof / (label + ".xml")
    labels = selected | CONTROLS
    result = subprocess.run(
        [sys.executable, "-m", "pytest", *[f"{TEST}::test_real_command_tree[{c}]" for c in sorted(labels)],
         "-q", "-p", "no:cacheprovider", "--junitxml=" + str(report)],
        cwd=repo, env={**os.environ, "PYTHONDONTWRITEBYTECODE": "1",
                       "FORCE_COLOR": "1", "NO_COLOR": "0", "TERM": "xterm"},
        capture_output=True, text=True, timeout=180,
    )
    (proof / (label + ".log")).write_text(result.stdout + result.stderr)
    assert report.exists(), (label, result.stdout, result.stderr)
    rows = list(ET.parse(report).iter("testcase"))
    observed = {r.attrib["classname"] + "::" + r.attrib["name"] for r in rows}
    failed = {r.attrib["classname"] + "::" + r.attrib["name"] for r in rows if r.find("failure") is not None}

    def names(items):
        return {PREFIX + c + "]" for c in items}
    assert result.returncode == (1 if expected else 0), (label, result.stdout, result.stderr)
    assert observed == names(labels) and len(rows) == len(observed), (label, observed ^ names(labels))
    assert not any(r.find("error") is not None or r.find("skipped") is not None for r in rows), label
    assert failed == names(expected), (label, sorted(failed), sorted(names(expected)), result.stdout)
    assert names(CONTROLS) <= observed - failed
    summary = dict(cut=label, pytest_exit=result.returncode, failed=sorted(failed),
                   green_controls=sorted(names(CONTROLS)), every_other_selected_case_green=True)
    (proof / (label + ".json")).write_text(json.dumps(summary, indent=2) + "\n")
    print(json.dumps(summary), flush=True)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--proof-dir", type=Path, required=True)
    args = parser.parse_args()
    proof = args.proof_dir.resolve()
    proof.mkdir(parents=True, exist_ok=True)
    decisions = cuts()
    originals = {p: (ROOT / p).read_bytes() for _, p, *_ in decisions}
    hashes = {p: hashlib.sha256(data).hexdigest() for p, data in originals.items()}
    with tempfile.TemporaryDirectory(prefix="red3874-cli-") as temporary:
        repo = Path(temporary) / "repo"
        shutil.copytree(ROOT, repo, ignore=shutil.ignore_patterns(
            ".git", ".claude", ".venv*", "bin", "__pycache__", ".pytest_cache"))
        run(repo, proof, "green", set(CASES), set())
        for label, path, before, after, expected in decisions:
            source = originals[path].decode()
            assert source.count(before) == 1, (label, "decision anchor changed")
            changed = source.replace(before, after, 1)
            assert api(changed) == api(source), (label, "imports/signatures changed")
            try:
                (repo / path).write_text(changed)
                run(repo, proof, label, expected, expected)
            finally:
                (repo / path).write_bytes(originals[path])
        run(repo, proof, "restored", set(CASES), set())
    assert all(hashlib.sha256((ROOT / p).read_bytes()).hexdigest() == h for p, h in hashes.items())
    print(f"PASS: {len(decisions)} exact named pytest-exit1 reverts; controls GREEN; original bytes unchanged")


if __name__ == "__main__":
    main()
