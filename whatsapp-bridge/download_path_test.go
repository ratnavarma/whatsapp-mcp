package main

// Test for patch 01-download-filename.patch (finding F1).
//
// A document's file name is chosen by whoever sent it. download_media must keep
// the saved file inside store/<chat>/ whatever that name says.

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDownloadStaysInsideChatFolder(t *testing.T) {
	chatDir := filepath.Join(testRoot, "store", testChat)
	// A sender-chosen name that climbs out of the chat folder.
	escaping := filepath.Join("..", "..", "made-up-outside.txt")
	insertMedia(t, "MADEUP-DL-1", "document", escaping)

	// The unpatched code returns an existing file at the joined path without
	// downloading. Put a file there so that this shortcut is observable without
	// a WhatsApp connection.
	outside := filepath.Join(chatDir, escaping)
	if err := os.MkdirAll(chatDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(outside, []byte("made-up"), 0o644); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(outside)

	ok, _, _, path, err := downloadMedia(nil, testStore, "MADEUP-DL-1", testChat)
	if ok || err == nil {
		if !inside(chatDir, path) {
			t.Fatalf("download used a path outside the chat folder: %q (chat folder %q)", path, chatDir)
		}
	}
}

// Regression: an ordinary file name keeps the same path and answer as before.
func TestDownloadOrdinaryNameUnchanged(t *testing.T) {
	chatDir := filepath.Join(testRoot, "store", testChat)
	insertMedia(t, "MADEUP-DL-2", "document", "made-up-report.pdf")
	if err := os.MkdirAll(chatDir, 0o755); err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(chatDir, "made-up-report.pdf")
	if err := os.WriteFile(want, []byte("%PDF made-up"), 0o644); err != nil {
		t.Fatal(err)
	}
	ok, mediaType, filename, path, err := downloadMedia(nil, testStore, "MADEUP-DL-2", testChat)
	if !ok || err != nil {
		t.Fatalf("ordinary download failed: ok=%v err=%v", ok, err)
	}
	if mediaType != "document" || filename != "made-up-report.pdf" || path != want {
		t.Fatalf("answer changed: type=%q filename=%q path=%q", mediaType, filename, path)
	}
	// And through the HTTP interface used by the MCP server.
	code, body := postJSON(t, "/api/download", map[string]string{"message_id": "MADEUP-DL-2", "chat_jid": testChat})
	if code != 200 || !contains(body, `"path":"`+want+`"`) || !contains(body, `"filename":"made-up-report.pdf"`) {
		t.Fatalf("HTTP answer changed: %d %s", code, body)
	}
}

func contains(s, sub string) bool { return len(sub) == 0 || indexOf(s, sub) >= 0 }

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
