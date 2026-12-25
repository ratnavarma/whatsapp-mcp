package main

// Test for patch 02-send-file-guard.patch (finding F2).
//
// send_file / send_audio_message pass a path to /api/send and the bridge reads
// and uploads that file. The bridge's own databases (WhatsApp session keys and
// all stored chats) and kernel pseudo-files must never be sent.
//
// Without a WhatsApp connection the unpatched bridge answers "Not connected"
// for every request, so the test checks that the patched bridge refuses these
// paths before anything else and that ordinary files still go the old way.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSendRefusesBridgeDatabasesAndProc(t *testing.T) {
	link := filepath.Join(testRoot, "made-up-voice.ogg")
	if err := os.Symlink(filepath.Join(testRoot, "store", "messages.db"), link); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(link)

	for _, p := range []string{
		filepath.Join(testRoot, "store", "messages.db"),
		filepath.Join(testRoot, "store", "..", "store", "messages.db"),
		link,
		"/proc/self/environ",
	} {
		_, body := postJSON(t, "/api/send", map[string]string{"recipient": "15550002222", "media_path": p})
		if !strings.Contains(body, `"success":false`) || !strings.Contains(body, "may not be sent") {
			t.Errorf("media_path %q was not refused: %s", p, body)
		}
	}
}

// Regression: an ordinary file (for example one fetched by download_media)
// still reaches the sending step exactly as before.
func TestSendOrdinaryFileUnchanged(t *testing.T) {
	dir := filepath.Join(testRoot, "store", testChat)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "made-up-photo.jpg")
	if err := os.WriteFile(p, []byte("made-up"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, body := postJSON(t, "/api/send", map[string]string{"recipient": "15550002222", "media_path": p})
	if code != 500 || !strings.Contains(body, "Not connected to WhatsApp") {
		t.Fatalf("ordinary file answer changed: %d %s", code, body)
	}
	code, body = postJSON(t, "/api/send", map[string]string{"recipient": "15550002222", "message": "made-up hello"})
	if code != 500 || !strings.Contains(body, "Not connected to WhatsApp") {
		t.Fatalf("text send answer changed: %d %s", code, body)
	}
}
