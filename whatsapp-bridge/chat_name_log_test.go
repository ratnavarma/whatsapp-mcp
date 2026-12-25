package main

// Test for patch 04-no-message-text-in-logs.patch (finding F5), added in the
// fix round.
//
// Group names and contact names are chosen by other people. GetChatName wrote
// them to the log, where they reach the host's log service (and can fake log
// lines). The chat JID may still be logged; the name must not be, and the name
// that GetChatName returns must not change.
//
// Covered here: the "existing chat name" path and the group-name path from
// history-sync data. The contact-name path needs a live whatsmeow client and is
// not run here (see REPORT.md, fix round).

import (
	"strings"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/proto/waHistorySync"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

func TestChatNamesNotLogged(t *testing.T) {
	// Existing chat with a stored name (a made-up contact).
	const knownChat = "15550004444@s.whatsapp.net"
	const knownName = "Made-up Neighbour 8812"
	if err := testStore.StoreChat(knownChat, knownName, time.Now()); err != nil {
		t.Fatal(err)
	}
	jid, _ := types.ParseJID(knownChat)
	logger := &recordLogger{}
	if got := GetChatName(nil, testStore, jid, knownChat, nil, "", logger); got != knownName {
		t.Fatalf("GetChatName answer changed: %q", got)
	}
	if strings.Contains(logger.all(), knownName) {
		t.Errorf("stored chat name was written to the log:\n%s", logger.all())
	}

	// New group, name taken from history-sync data (no client call needed).
	const groupChat = "120363000000000099@g.us"
	const groupName = "Made-up Allotment Group 3141"
	gjid, _ := types.ParseJID(groupChat)
	conv := &waHistorySync.Conversation{ID: proto.String(groupChat), DisplayName: proto.String(groupName)}
	logger = &recordLogger{}
	if got := GetChatName(nil, testStore, gjid, groupChat, conv, "", logger); got != groupName {
		t.Fatalf("GetChatName answer changed for a group: %q", got)
	}
	if strings.Contains(logger.all(), groupName) {
		t.Errorf("group name was written to the log:\n%s", logger.all())
	}
	if !strings.Contains(logger.all(), groupChat) {
		t.Errorf("log no longer says which chat was named:\n%s", logger.all())
	}
}
