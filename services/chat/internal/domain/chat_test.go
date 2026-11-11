package domain_test

import (
	"strings"
	"testing"

	"github.com/Skirja/findme-jobfinding/services/chat/internal/domain"
)

// TC-CHAT-404: message content is 1–2000 characters after trimming, without
// control characters other than newline and tab (ADR-0023 §8).
func TestTC_CHAT_404_NormalizeContent(t *testing.T) {
	for _, tc := range []struct {
		in, out, code string
	}{
		{"  Halo  ", "Halo", ""},
		{"baris\nkedua\tdan tab", "baris\nkedua\tdan tab", ""},
		{"", "", "required"},
		{"   \n ", "", "required"},
		{"a\x00b", "", "invalid_format"},
		{"a\x1bb", "", "invalid_format"},
		{strings.Repeat("é", 2000), strings.Repeat("é", 2000), ""},
		{strings.Repeat("x", 2001), "", "too_long"},
		{"\xff", "", "invalid_format"},
	} {
		out, code := domain.NormalizeContent(tc.in)
		if out != tc.out || code != tc.code {
			t.Errorf("NormalizeContent(%q) = %q, %q; want %q, %q", tc.in, out, code, tc.out, tc.code)
		}
	}
}

// TC-CHAT-409: clients may report online or away only.
func TestTC_CHAT_409_ValidPresence(t *testing.T) {
	if !domain.ValidPresence("online") || !domain.ValidPresence("away") || domain.ValidPresence("offline") || domain.ValidPresence("") {
		t.Fatal("presence states")
	}
}
