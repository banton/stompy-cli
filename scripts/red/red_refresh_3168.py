"""Refreshed October PR: behavioral decisions, exact named RED and controls."""
from pathlib import Path
import red_3849_sessions as driver

if __name__ == "__main__":
    engine = driver.engine
    engine.ROOT = Path(__file__).resolve().parents[2]
    engine.TEST = 'scripts/red/test_refresh_3168.py'
    engine.PREFIX = 'scripts.red.test_refresh_3168::'
    case = lambda label: "test_command[" + label + "]"
    engine.CONTROLS = {engine.PREFIX + case('valid_delete_control')}
    engine.REVERTS = [
        ('admit_blank_project_name', 'cmd/project.go', 'if strings.TrimSpace(args[0]) == "" {', 'if false && strings.TrimSpace(args[0]) == "" {', {'test_command[blank_name_refused]'}),
    ]
    driver.run_reverts()
