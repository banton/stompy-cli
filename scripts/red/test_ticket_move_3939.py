"""Real Cobra command cases against an HTTP response fixture."""

import json
import re
import subprocess
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[2]
CASES = {
    **{status: 'TestTicket3939_MoveAlreadyUsesServerMessage/' + status
       for status in ('parked', 'resolved', 'in_progress')},
    'missing_message': 'TestTicket3939_MoveAlreadyWithoutMessageIsStillTruthful',
    'real_move': 'TestTicket3939_ControlRealMoveKeepsMovedTo',
    'move_refusal': 'TestTicket3939_ControlMoveRefusalRemainsError',
    'search_json': 'TestSearchRoutes_JSONIsTheAPIObject/-o_json_context_search_slimy',
    'search_refusal': 'TestSearchRoutes_ServerErrorIsAnErrorNotAnEmptyList/search_q',
}


@pytest.fixture(scope='session')
def binary(tmp_path_factory):
    path = tmp_path_factory.mktemp('move-3939') / 'cmd.test'
    subprocess.run(['go', 'test', '-c', '-o', str(path), './cmd'], cwd=ROOT, check=True, timeout=120)
    return path


@pytest.mark.parametrize('case', CASES)
def test_real_command_tree(binary, case):
    name = CASES[case]
    result = subprocess.run([
        'go', 'tool', 'test2json', '-p', 'cmd', str(binary), '-test.v',
        '-test.run', '/'.join('^' + re.escape(part) + '$' for part in name.split('/')),
        '-test.timeout=10s',
    ], cwd=ROOT, capture_output=True, text=True, timeout=15)
    rows = [json.loads(line) for line in result.stdout.splitlines()]
    verdicts = {r['Test']: r['Action'] for r in rows if r.get('Test') and r['Action'] in {'pass','fail','skip'}}
    leaves = {n:v for n,v in verdicts.items() if not any(other.startswith(n+'/') for other in verdicts)}
    assert set(leaves) == {name}, result.stdout + result.stderr
    assert result.returncode == 0 and leaves[name] == 'pass', result.stdout + result.stderr
