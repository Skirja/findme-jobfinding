package chat_test

import (
	"testing"

	"github.com/Skirja/findme-jobfinding/services/chat/internal/app/chat"
)

// TC-CHAT-415: origins compare case-insensitively without a trailing slash;
// a "null" origin is never allowed.
func TestTC_CHAT_415_NormalizeOrigin(t *testing.T) {
	for in, want := range map[string]string{
		"https://FINDME.test/":  "https://findme.test",
		"http://localhost:5173": "http://localhost:5173",
		"null":                  "",
		"  ":                    "",
	} {
		if got := chat.NormalizeOrigin(in); got != want {
			t.Errorf("NormalizeOrigin(%q) = %q, want %q", in, got, want)
		}
	}
}
