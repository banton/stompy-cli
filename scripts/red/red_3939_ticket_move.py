"""Ticket retry classification, authored message and fallback decisions."""
from pathlib import Path
import red_3849_sessions as driver

if __name__ == '__main__':
    engine = driver.engine
    engine.ROOT = Path(__file__).resolve().parents[2]
    engine.TEST = 'scripts/red/test_ticket_move_3939.py'
    engine.PREFIX = 'scripts.red.test_ticket_move_3939::'
    case = lambda label: 'test_real_command_tree[' + label + ']'
    engine.CONTROLS = {engine.PREFIX + case(c) for c in ('move_refusal','search_json','search_refusal')}
    statuses = {case(c) for c in ('parked','resolved','in_progress')}
    engine.REVERTS = [
        ('retry_claims_new_move','cmd/ticket.go','if resp.Unchanged {','if false && resp.Unchanged {',statuses|{case('missing_message')}),
        ('real_move_claims_retry','cmd/ticket.go','if resp.Unchanged {','if true {',{case('real_move')}),
        ('authored_message_discarded','cmd/ticket.go','message := resp.Message','message := ""',statuses),
        ('empty_message_not_filled','cmd/ticket.go','if message == "" {','if false && message == "" {',{case('missing_message')}),
    ]
    driver.run_reverts()
