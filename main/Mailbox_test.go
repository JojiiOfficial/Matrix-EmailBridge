package main

import "testing"

func TestSetupMailbox(t *testing.T) {
	fields := []string{"imap", "host", "user", "pass"}
	if got := setupMailbox(fields); got != "INBOX" {
		t.Errorf("default mailbox = %q", got)
	}
	if got := setupMailbox(append(fields, " INBOX/Project  Reports ", "false")); got != "INBOX/Project  Reports" {
		t.Errorf("mailbox = %q", got)
	}
}

func TestSetMailboxArgument(t *testing.T) {
	for message, want := range map[string]string{
		"!setmailbox INBOX":                      "INBOX",
		"!setmailbox   INBOX/Project  Reports  ": "INBOX/Project  Reports",
		"!setmailbox":                            "",
		"!setmailbox   ":                         "",
		"!setmailboxes INBOX":                    "",
	} {
		if got := setMailboxArgument(message); got != want {
			t.Errorf("%q: got %q, want %q", message, got, want)
		}
	}
}
