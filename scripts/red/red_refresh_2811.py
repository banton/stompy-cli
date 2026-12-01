"""Offline ratchet decisions, exact named RED; no import/wiring reverts."""
from pathlib import Path
import red_3849_sessions as driver

if __name__ == "__main__":
    engine = driver.engine
    engine.ROOT = Path(__file__).resolve().parents[2]
    engine.TEST = "scripts/red/test_refresh_2811.py"
    engine.PREFIX = "scripts.red.test_refresh_2811::"
    case = lambda label: "test_gate[" + label + "]"
    engine.CONTROLS = {engine.PREFIX + case(c) for c in (
        "SizeRatchet.test_exactly_500_lines_passes",
        "SizeRatchet.test_unchanged_legacy_debt_passes",
        "CloneRatchet.test_unchanged_legacy_clone_passes_and_ignores_line_drift_and_order",
    )}
    file = "scripts/ratchet.py"
    engine.REVERTS = [
        ("admit_new_oversize_file", file,
         'failures.append(\n                f"NEW: {rel} is a new file over {FLOOR} lines ({lines}) -- new modules are born small"\n            )',
         "pass",
         {case("SizeRatchet.test_new_501_line_file_fails"),
          case("SizeRatchet.test_nested_production_module_is_seen")}),
        ("allow_legacy_size_growth", file,
         "elif lines > recorded:", "elif False and lines > recorded:",
         {case("SizeRatchet.test_growth_of_grandfathered_file_fails")}),
        ("ignore_unrecorded_shrink", file,
         "elif lines < recorded:", "elif False and lines < recorded:",
         {case("SizeRatchet.test_unrecorded_shrink_is_stale")}),
        ("ignore_deleted_source", file,
         "if rel not in current:", "if False and rel not in current:",
         {case("SizeRatchet.test_deleted_file_is_stale")}),
        ("admit_new_clone", file,
         'failures.append(f"NEW: {a} <-> {b} ({info[\'lines\']} lines, {info[\'tokens\']} tokens) -- clone not in baseline")',
         "pass", {case("CloneRatchet.test_new_clone_fails")}),
        ("allow_clone_repetition_growth", file,
         'elif info["count"] > rec["count"]:',
         'elif False and info["count"] > rec["count"]:',
         {case("CloneRatchet.test_increased_repetitions_fail")}),
        ("ignore_fixed_clone", file,
         'if cur is None or cur["count"] < rec["count"]:',
         'if False and (cur is None or cur["count"] < rec["count"]):',
         {case("CloneRatchet.test_fixed_clone_is_stale")}),
        ("allow_baseline_growth", file,
         'if baseline is not None and (bad := growth(current, baseline, clones)):',
         'if False and baseline is not None and (bad := growth(current, baseline, clones)):',
         {case("SizeRatchet.test_write_baseline_refuses_growth_and_accepts_shrink")}),
    ]
    driver.run_reverts()
