package main

// Second test for patch 03-send-rate-limit.patch (finding F4), added in the fix
// round.
//
// Malformed requests (no recipient: 400) must not use up the send quota, but the
// limit must still exist. Works in any order with the other send tests: invalid
// requests must always get 400, and valid ones must get 429 within 11 tries.

import (
	"strings"
	"testing"
)

func TestSendLimitIgnoresInvalidRequests(t *testing.T) {
	for i := 0; i < 15; i++ {
		code, body := postJSON(t, "/api/send", map[string]string{"recipient": "", "message": "made-up invalid"})
		if code != 400 {
			t.Fatalf("invalid request %d got %d instead of 400 (rejected requests use up the send quota?): %s", i+1, code, body)
		}
	}
	limited := false
	for i := 0; i < 11; i++ {
		code, body := postJSON(t, "/api/send", map[string]string{"recipient": "15550005555", "message": "made-up burst"})
		if code == 429 {
			if !strings.Contains(body, `"success":false`) {
				t.Fatalf("429 answer is not the usual JSON shape: %s", body)
			}
			limited = true
			break
		}
	}
	if !limited {
		t.Fatal("11 valid sends in a row were all accepted; there is no send limit")
	}
}
