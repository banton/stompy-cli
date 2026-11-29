package cmd

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestTicket3939_MoveAlreadyUsesServerMessage(t *testing.T) {
	for _, status := range []string{"parked", "resolved", "in_progress"} {
		t.Run(status, func(t *testing.T) {
			body := `{"id":7,"title":"retry","status":"` + status + `","unchanged":true,"message":"already ` + status + ` (server detail)"}`
			out, requests, err := runCLI(t, replyJSON(200, body), "-p", "proj", "ticket", "move", "7", "--status", status)
			if err != nil || !strings.Contains(out, "Ticket #7 already "+status+" (server detail)") || strings.Contains(out, "moved to") {
				t.Fatalf("truthful retry: %v %q", err, out)
			}
			if len(requests) != 1 || requests[0].method != "POST" || requests[0].path != "/projects/proj/tickets/7/move" {
				t.Fatalf("move route: %+v", requests)
			}
			var sent map[string]string
			if err := json.Unmarshal([]byte(requests[0].body), &sent); err != nil || len(sent) != 1 || sent["status"] != status {
				t.Fatalf("request changed: %v %+v", err, requests)
			}
		})
	}
}

func TestTicket3939_MoveAlreadyWithoutMessageIsStillTruthful(t *testing.T) {
	out, requests, err := runCLI(t, replyJSON(200, `{"id":7,"status":"parked","unchanged":true}`),
		"-p", "proj", "ticket", "move", "7", "--status", "parked")
	if err != nil || len(requests) != 1 || !strings.Contains(out, "Ticket #7 already parked") || strings.Contains(out, "moved to") {
		t.Fatalf("missing message: %v %+v %q", err, requests, out)
	}
}

func TestTicket3939_ControlRealMoveKeepsMovedTo(t *testing.T) {
	for _, extra := range []string{"", `,"unchanged":false,"message":"already parked"`} {
		t.Run(extra, func(t *testing.T) {
			out, requests, err := runCLI(t, replyJSON(200, `{"id":7,"status":"parked"`+extra+`}`),
				"-p", "proj", "ticket", "move", "7", "--status", "parked")
			if err != nil || len(requests) != 1 || !strings.Contains(out, "Ticket #7 moved to parked") || strings.Contains(out, "already") {
				t.Fatalf("real move: %v %+v %q", err, requests, out)
			}
		})
	}
}

func TestTicket3939_ControlMoveRefusalRemainsError(t *testing.T) {
	out, requests, err := runCLI(t, replyJSON(422, `{"detail":"illegal transition"}`),
		"-p", "proj", "ticket", "move", "7", "--status", "resolved")
	if err == nil || len(requests) != 1 || out != "" || !strings.Contains(err.Error(), "illegal transition") {
		t.Fatalf("refusal: %v %+v %q", err, requests, out)
	}
}
