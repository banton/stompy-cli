"""Execute exact real-command-tree cases; unknown flags fail, never hang."""

import json
import re
import subprocess
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[2]
SCOPES = ("omitted", "wildcard", "explicit-list", "filters", "project-page")
INVALID = ("mixed", "empty", "blank", "empty-member", "cap", "zero-total", "total-cap",
           "zero-per-project", "per-project-cap", "negative-page", "page-cap", "explicit-page", "singular-page")
CASES = {
    **{case: "TestTicket3913_ScopeRequest/" + case for case in SCOPES},
    **{"invalid-" + case: "TestTicket3913_InvalidScopeMakesNoRequest/" + case for case in INVALID},
    "json": "TestTicket3913_JSONPreservesGroupedShape",
    "table": "TestTicket3913_TableNamesEveryGroupAndRefusal",
    "singular-control": "TestTicket3913_ControlExplicitProjectKeepsLegacyShape",
    "refusal-control": "TestTicket3913_ControlRefusalIsNotEmptySuccess",
}


@pytest.fixture(scope="session")
def binary(tmp_path_factory: pytest.TempPathFactory) -> Path:
    path = tmp_path_factory.mktemp("search3913") / "cmd.test"
    subprocess.run(["go", "test", "-c", "-o", str(path), "./cmd"], cwd=ROOT, check=True, timeout=120)
    return path


@pytest.mark.parametrize("case", CASES)
def test_real_command_tree(binary: Path, case: str) -> None:
    name = CASES[case]
    result = subprocess.run([
        "go", "tool", "test2json", "-p", "cmd", str(binary), "-test.v",
        "-test.run", "/".join("^" + re.escape(part) + "$" for part in name.split("/")),
        "-test.timeout=10s",
    ], cwd=ROOT, capture_output=True, text=True, timeout=15)
    rows = [json.loads(line) for line in result.stdout.splitlines()]
    verdicts = {r["Test"]: r["Action"] for r in rows if r.get("Test") and r["Action"] in {"pass", "fail", "skip"}}
    leaves = {n: v for n, v in verdicts.items() if not any(other.startswith(n + "/") for other in verdicts)}
    assert set(leaves) == {name}, result.stdout + result.stderr
    assert result.returncode == 0 and leaves[name] == "pass", result.stdout + result.stderr
