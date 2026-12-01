"""Offline gate probes exposed as individual exact RED identities."""
import subprocess
import sys
from pathlib import Path
import pytest
ROOT = Path(__file__).resolve().parents[2]
CASES = ['SizeRatchet.test_new_501_line_file_fails', 'SizeRatchet.test_exactly_500_lines_passes', 'SizeRatchet.test_growth_of_grandfathered_file_fails', 'SizeRatchet.test_unchanged_legacy_debt_passes', 'SizeRatchet.test_unrecorded_shrink_is_stale', 'SizeRatchet.test_deleted_file_is_stale', 'SizeRatchet.test_classified_test_and_generated_are_exempt', 'SizeRatchet.test_nested_production_module_is_seen', 'SizeRatchet.test_write_baseline_refuses_growth_and_accepts_shrink', 'SizeRatchet.test_exclude_without_reason_is_rejected', 'CloneRatchet.test_new_clone_fails', 'CloneRatchet.test_increased_repetitions_fail', 'CloneRatchet.test_unchanged_legacy_clone_passes_and_ignores_line_drift_and_order', 'CloneRatchet.test_fixed_clone_is_stale', 'CloneRatchet.test_missing_fragment_is_an_error_not_zero', 'CloneRatchet.test_write_baseline_growth_detected']

@pytest.mark.parametrize("case", CASES)
def test_gate(case):
    p = subprocess.run([sys.executable, "-m", "unittest", "scripts.test_ratchet." + case, "-v"], cwd=ROOT, capture_output=True, text=True, timeout=15)
    assert p.returncode == 0, p.stdout + p.stderr
    assert "Ran 1 test" in p.stderr and "OK" in p.stderr, p.stdout + p.stderr
