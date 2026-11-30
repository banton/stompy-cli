"""Run exact real command-tree cases; compilation/unknown flags cannot masquerade as RED."""

import json
import re
import subprocess
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[2]
OPERATIONS = ("board", "tickets")
REQUESTS = ("projects", "wildcard", "filters", "project-page", "repeated", "unicode")
INVALID = ("mixed", "empty", "blank", "empty-member", "wildcard-member", "cap", "long", "nul",
           "zero-total", "total-cap", "zero-per-project", "per-project-cap", "negative-page", "page-cap",
           "explicit-page", "unselected-budget", "unselected-page", "singular-budget", "singular-page")
FILTERS = ("board-since", "board-kinds", "tickets-type", "tickets-priority", "tickets-fields", "tickets-grep",
           "tickets-offset-negative", "tickets-offset-cap", "tickets-singular-filter")
CASES = {
    **{f"request-{op}-{case}": f"TestRead3874_Request/{op}/{case}" for op in OPERATIONS for case in REQUESTS},
    **{f"invalid-{op}-{case}": f"TestRead3874_InvalidScopeBeforeHTTP/{op}/{case}"
       for op in OPERATIONS for case in INVALID},
    **{f"filter-{case}": f"TestRead3874_InvalidFiltersBeforeHTTP/{case}" for case in FILTERS},
    **{f"json-{op}": f"TestRead3874_JSONPreservesEnvelope/{op}" for op in OPERATIONS},
    **{f"yaml-{op}": f"TestRead3874_YAMLPreservesEnvelope/{op}" for op in OPERATIONS},
    **{f"table-{op}": f"TestRead3874_TableShowsGroupsRefusalsAndPaging/{op}" for op in OPERATIONS},
    **{f"state-{op}-{state}": f"TestRead3874_AllRefusedAndEmpty/{op}/{state}"
       for op in OPERATIONS for state in ("empty", "refused")},
    **{f"control-{op}-{selection}": f"TestRead3874_ControlLegacySelectionAndWire/{op}/{selection}"
       for op in OPERATIONS for selection in ("default", "explicit")},
    **{f"control-{op}-http-refusal": f"TestRead3874_ControlHTTPRefusalIsNotEmptySuccess/{op}" for op in OPERATIONS},
}


@pytest.fixture(scope="session")
def binary(tmp_path_factory: pytest.TempPathFactory) -> Path:
    path = tmp_path_factory.mktemp("reads3874") / "cmd.test"
    subprocess.run(["go", "test", "-c", "-o", str(path), "./cmd"], cwd=ROOT, check=True, timeout=120)
    return path


@pytest.mark.parametrize("case", CASES)
def test_real_command_tree(binary: Path, case: str) -> None:
    name = CASES[case]
    result = subprocess.run([
        "go", "tool", "test2json", "-p", "cmd", str(binary), "-test.v",
        "-test.run", "/".join("^" + re.escape(part) + "$" for part in name.split("/")), "-test.timeout=10s",
    ], cwd=ROOT, capture_output=True, text=True, timeout=15)
    rows = [json.loads(line) for line in result.stdout.splitlines()]
    verdicts = {r["Test"]: r["Action"] for r in rows
                if r.get("Test") and r["Action"] in {"pass", "fail", "skip"}}
    leaves = {n: v for n, v in verdicts.items() if not any(other.startswith(n + "/") for other in verdicts)}
    assert set(leaves) == {name}, result.stdout + result.stderr
    assert result.returncode == 0 and leaves[name] == "pass", result.stdout + result.stderr
