"""Held contract: behavioral RED, never lifts the policy hold."""
from pathlib import Path
import red_3849_sessions as driver

if __name__ == "__main__":
    engine = driver.engine
    engine.ROOT = Path(__file__).resolve().parents[2]
    engine.TEST = "scripts/red/test_refresh_2724.py"
    engine.PREFIX = "scripts.red.test_refresh_2724::"
    engine.CONTROLS = {engine.PREFIX + "test_command[active_control]", engine.PREFIX + "test_command[older_control]"}
    engine.REVERTS = [
        ('omit_lifecycle_header', 'cmd/context_read.go', 'if resp.Lifecycle != "" && resp.Lifecycle != "active" {', 'if false && resp.Lifecycle != "" && resp.Lifecycle != "active" {', {'test_command[archived]', 'test_command[parked]', 'test_command[delivered]'}),
        ('recall_loses_API_object', 'cmd/context_read.go', '// STOMPY-2724: -o json/yaml is the API object, state and review date included.\n\t\tif !isTableOutput() {', '// STOMPY-2724: -o json/yaml is the API object, state and review date included.\n\t\tif false && !isTableOutput() {', {'test_command[recall_json]'}),
        ('omit_list_lifecycle', 'cmd/context_read.go', 'dashIfEmpty(c.Lifecycle),', 'dashIfEmpty(""),', {'test_command[list_state]'}),
        ('omit_list_review_date', 'cmd/context_read.go', 'dashIfEmpty(c.ReviewAfter),', 'dashIfEmpty(""),', {'test_command[list_state]'}),
        ('list_loses_API_object', 'cmd/context_read.go', 'if !isTableOutput() {\n\t\t\tfmt.Print(getFormatter().FormatRaw(resp.Raw))\n\t\t\treturn nil\n\t\t}\n\n\t\tf := getFormatter()\n\t\theaders', 'if false && !isTableOutput() {\n\t\t\tfmt.Print(getFormatter().FormatRaw(resp.Raw))\n\t\t\treturn nil\n\t\t}\n\n\t\tf := getFormatter()\n\t\theaders', {'test_command[list_json]'}),
    ]
    driver.run_reverts()
