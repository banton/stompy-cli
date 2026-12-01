"""Original command-tree guards exposed as named pytest RED oracles."""
import json
import subprocess
from pathlib import Path
import pytest
ROOT = Path(__file__).resolve().parents[2]
@pytest.fixture(scope="session")
def results():
    p = subprocess.run(["go", "test", "./cmd", "-json", "-count=1", "-timeout=120s", "-run", PATTERN], cwd=ROOT, capture_output=True, text=True, timeout=160)
    assert p.returncode in (0, 1), p.stdout + p.stderr
    rows = [json.loads(line) for line in p.stdout.splitlines()]
    assert rows and not any(r.get("Action") == "build-fail" for r in rows), p.stdout + p.stderr
    states = {r["Test"]: r["Action"] for r in rows if "Test" in r and r["Action"] in {"pass", "fail", "skip"}}
    assert states and "skip" not in states.values(), p.stdout + p.stderr
    package = {r["Package"] for r in rows if "Test" not in r and r["Action"] == "fail"}
    failed = {r["Package"] for r in rows if "Test" in r and r["Action"] == "fail"}
    assert package == failed, p.stdout + p.stderr
    return states, p.stdout + p.stderr

PATTERN = 'TestToolTextRefusal|TestControlToolText|TestFileUpload|TestContextLinks'
CASES = {'tool_refusals': ['TestToolTextRefusalExitsNonZero/a_b', 'TestToolTextRefusalExitsNonZero/context_explore', 'TestToolTextRefusalExitsNonZero/context_dashboard', 'TestToolTextRefusalExitsNonZero/brief_gone'], 'duplicate_notice': ['TestFileUploadDuplicateSaysNotStoredAgain'], 'replace_notice': ['TestFileUploadReplaceNamesTheReplacedFile'], 'links_read': ['TestContextLinksReadsTheEdgesRoute'], 'text_result_control': ['TestControlToolTextResultStillPrintsAndExitsZero']}

@pytest.mark.parametrize("case", CASES)
def test_command(case, results):
    states, output = results
    assert all(name in states for name in CASES[case]), output
    assert all(states[name] == "pass" for name in CASES[case]), output
