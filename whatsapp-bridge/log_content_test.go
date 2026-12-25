package main

// Test for patch 04-no-message-text-in-logs.patch (finding F5).
//
// The bridge's standard output goes to the host's log service. Message text,
// file names and media keys must not be written there; the database must still
// receive the full message.

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/proto/waCommon"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/proto/waHistorySync"
	"go.mau.fi/whatsmeow/proto/waWeb"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"
)

// recordLogger keeps every log line so the test can inspect it.
type recordLogger struct {
	mu    sync.Mutex
	lines []string
}

func (l *recordLogger) add(f string, a ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, fmt.Sprintf(f, a...))
}
func (l *recordLogger) Warnf(f string, a ...any)  { l.add(f, a...) }
func (l *recordLogger) Errorf(f string, a ...any) { l.add(f, a...) }
func (l *recordLogger) Infof(f string, a ...any)  { l.add(f, a...) }
func (l *recordLogger) Debugf(f string, a ...any) { l.add(f, a...) }
func (l *recordLogger) Sub(string) waLog.Logger   { return l }
func (l *recordLogger) all() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return strings.Join(l.lines, "\n")
}

func TestIncomingMessageTextNotLogged(t *testing.T) {
	const text = "made-up private note 4711"
	chat, _ := types.ParseJID(testChat)
	evt := &events.Message{
		Info: types.MessageInfo{
			MessageSource: types.MessageSource{Chat: chat, Sender: chat},
			ID:            "MADEUP-LOG-1",
			Timestamp:     time.Now(),
		},
		Message: &waE2E.Message{Conversation: proto.String(text)},
	}
	logger := &recordLogger{}
	out := captureStdout(t, func() { handleMessage(nil, testStore, evt, logger) })
	if strings.Contains(out+logger.all(), text) {
		t.Errorf("incoming message text was written to the log:\n%s%s", out, logger.all())
	}
	var stored string
	if err := testStore.db.QueryRow("SELECT content FROM messages WHERE id = ?", "MADEUP-LOG-1").Scan(&stored); err != nil || stored != text {
		t.Fatalf("message not stored as before: %q %v", stored, err)
	}
}

func TestHistorySyncTextNotLogged(t *testing.T) {
	const text = "made-up history note 0815"
	ts := uint64(time.Now().Unix())
	hs := &events.HistorySync{Data: &waHistorySync.HistorySync{
		Conversations: []*waHistorySync.Conversation{{
			ID: proto.String(testChat),
			Messages: []*waHistorySync.HistorySyncMsg{{
				Message: &waWeb.WebMessageInfo{
					Key:              &waCommon.MessageKey{ID: proto.String("MADEUP-LOG-2"), FromMe: proto.Bool(false)},
					Message:          &waE2E.Message{Conversation: proto.String(text)},
					MessageTimestamp: proto.Uint64(ts),
				},
			}},
		}},
	}}
	logger := &recordLogger{}
	out := captureStdout(t, func() { handleHistorySync(nil, testStore, hs, logger) })
	if strings.Contains(out+logger.all(), text) {
		t.Errorf("history message text was written to the log:\n%s%s", out, logger.all())
	}
	var stored string
	if err := testStore.db.QueryRow("SELECT content FROM messages WHERE id = ?", "MADEUP-LOG-2").Scan(&stored); err != nil || stored != text {
		t.Fatalf("history message not stored as before: %q %v", stored, err)
	}
}

func TestOutgoingMessageTextNotLogged(t *testing.T) {
	const text = "made-up outgoing note 1234"
	var code int
	var body string
	out := captureStdout(t, func() {
		code, body = postJSON(t, "/api/send", map[string]string{"recipient": "15550002222", "message": text})
	})
	if strings.Contains(out, text) {
		t.Errorf("outgoing message text was written to the log:\n%s", out)
	}
	if code != 500 || !strings.Contains(body, "Not connected to WhatsApp") {
		t.Fatalf("send answer changed: %d %s", code, body)
	}
}
