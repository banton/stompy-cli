"""Refreshed October PR: behavioral decisions, exact named RED and controls."""
from pathlib import Path
import red_3849_sessions as driver

if __name__ == "__main__":
    engine = driver.engine
    engine.ROOT = Path(__file__).resolve().parents[2]
    engine.TEST = 'scripts/red/test_refresh_3125.py'
    engine.PREFIX = 'scripts.red.test_refresh_3125::'
    case = lambda label: "test_command[" + label + "]"
    engine.CONTROLS = {engine.PREFIX + case('text_result_control')}
    engine.REVERTS = [
        ('refusal_becomes_success', 'cmd/tool_text.go', 'return code, message, code != ""', 'return code, message, false', {'test_command[tool_refusals]'}),
        ('omit_duplicate_notice', 'cmd/file.go', 'if resp.IsDuplicate {', 'if false && resp.IsDuplicate {', {'test_command[duplicate_notice]'}),
        ('omit_replace_notice', 'cmd/file.go', 'if resp.ReplacedFileID != nil {', 'if false && resp.ReplacedFileID != nil {', {'test_command[replace_notice]'}),
        ('read_context_instead_of_edges', 'internal/api/contexts.go', '/contexts/%s/edges', '/contexts/%s', {'test_command[links_read]'}),
    ]
    driver.run_reverts()
