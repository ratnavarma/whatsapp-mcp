package main

// Shared set-up for the bridge tests. The tests only use functions that already
// exist in the unpatched main.go, so every test compiles with and without the
// patches and fails or passes on its own assertions.
//
// No WhatsApp account is used: the REST server is started with a nil client,
// which whatsmeow reports as "not connected". All names, numbers and texts are
// made up.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

var (
	testStore   *MessageStore
	testBaseURL string
	testRoot    string
)

// A made-up direct chat (the 555 range is reserved for fiction).
const testChat = "15550001111@s.whatsapp.net"

func TestMain(m *testing.M) {
	root, err := os.MkdirTemp("", "bridge-test-")
	if err != nil {
		panic(err)
	}
	if root, err = filepath.EvalSymlinks(root); err != nil {
		panic(err)
	}
	testRoot = root
	// The bridge uses paths relative to its working directory ("store/...").
	if err := os.Chdir(root); err != nil {
		panic(err)
	}
	testStore, err = NewMessageStore()
	if err != nil {
		panic(err)
	}
	if err := testStore.StoreChat(testChat, "Made-up Contact", time.Now()); err != nil {
		panic(err)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	startRESTServer(nil, testStore, port)
	testBaseURL = fmt.Sprintf("http://127.0.0.1:%d", port)
	for i := 0; i < 200; i++ {
		c, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if err == nil {
			c.Close()
			break
		}
		time.Sleep(25 * time.Millisecond)
	}

	code := m.Run()
	testStore.Close()
	os.Chdir("/")
	os.RemoveAll(root)
	os.Exit(code)
}

// postJSON sends a JSON body to the bridge's local REST interface.
func postJSON(t *testing.T, path string, body any) (int, string) {
	t.Helper()
	b, _ := json.Marshal(body)
	resp, err := http.Post(testBaseURL+path, "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatalf("POST %s: %v", path, err)
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(out)
}

// captureStdout runs fn and returns what it printed to standard output.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	done := make(chan string)
	go func() {
		b, _ := io.ReadAll(r)
		done <- string(b)
	}()
	func() {
		defer func() { os.Stdout = old }()
		fn()
	}()
	w.Close()
	return <-done
}

// insertMedia stores a made-up media message row the way the bridge does.
func insertMedia(t *testing.T, id, mediaType, filename string) {
	t.Helper()
	err := testStore.StoreMessage(id, testChat, "15550001111", "", time.Now(), false,
		mediaType, filename, "", nil, nil, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
}

// inside reports whether path p lies inside directory dir.
func inside(dir, p string) bool {
	rel, err := filepath.Rel(dir, p)
	if err != nil {
		return false
	}
	return rel != ".." && !filepath.IsAbs(rel) && (len(rel) < 3 || rel[:3] != "../")
}
