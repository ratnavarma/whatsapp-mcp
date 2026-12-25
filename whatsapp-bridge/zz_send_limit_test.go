package main

// Test for patch 03-send-rate-limit.patch (finding F4).
//
// The file name starts with "zz" so that this test runs after the other send
// tests in the same test binary (Go runs files in name order); check.sh also
// runs it alone in a fresh process.

import (
	"strings"
	"testing"
)

func TestSendIsRateLimited(t *testing.T) {
	limited := false
	for i := 0; i < 11; i++ {
		code, body := postJSON(t, "/api/send", map[string]string{"recipient": "15550003333", "message": "made-up burst"})
		if code == 429 {
			if !strings.Contains(body, `"success":false`) {
				t.Fatalf("429 answer is not the usual JSON shape: %s", body)
			}
			limited = true
			break
		}
	}
	if !limited {
		t.Fatal("11 sends in a row were all accepted; there is no send limit")
	}
}
