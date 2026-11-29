package registry

import (
	"encoding/base64"
	"strings"
	"testing"
	"time"
)

func TestTicketRoundTrip(t *testing.T) {
	secret := base64.RawURLEncoding.EncodeToString([]byte("ticket-secret"))
	now := time.Unix(1_700_000_000, 0)
	ticket := SignTicket(secret, "org/module/aws/1.0.0", now.Add(5*time.Minute))

	if !ValidateTicket(secret, "org/module/aws/1.0.0", ticket, now) {
		t.Fatalf("ticket %q did not validate", ticket)
	}
	if ValidateTicket(secret, "org/module/aws/1.0.0", ticket, now.Add(6*time.Minute)) {
		t.Error("expired ticket validated")
	}
	if ValidateTicket(secret, "org/module/aws/2.0.0", ticket, now) {
		t.Error("ticket validated for another version")
	}
	if ValidateTicket(secret, "org/module/aws/1.0.0", ticket+"0", now) {
		t.Error("tampered ticket validated")
	}
	if ValidateTicket("", "org/module/aws/1.0.0", ticket, now) {
		t.Error("ticket validated without a secret")
	}
}

func TestTicketRejectsMalformedValues(t *testing.T) {
	secret := base64.RawURLEncoding.EncodeToString([]byte("ticket-secret"))
	now := time.Unix(1_700_000_000, 0)
	for _, ticket := range []string{"", ".", "notanumber.abc", "1700000000", "1700000000.zz"} {
		if ValidateTicket(secret, "path", ticket, now) {
			t.Errorf("malformed ticket %q validated", ticket)
		}
	}
	if ticket := SignTicket(secret, "path", now); strings.Count(ticket, ".") != 1 {
		t.Errorf("ticket %q is not <expiry>.<signature>", ticket)
	}
}
