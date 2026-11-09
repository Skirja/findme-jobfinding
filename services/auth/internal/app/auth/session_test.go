package auth_test

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/domain"
)

func refreshIn(tok string) auth.RefreshInput {
	return auth.RefreshInput{Token: tok, IP: "203.0.113.7", UserAgent: "test-agent"}
}

// TC-AUTH-107: refresh rotates the token inside the same session; the sid
// stays the same and the old token is consumed.
func TestTC_AUTH_107_RefreshRotates(t *testing.T) {
	h := newHarness(t)
	s0 := h.register(t, "budi@example.com", domain.RoleSeeker)
	h.advance(10 * time.Minute)
	s1, err := h.svc.Refresh(t.Context(), refreshIn(s0.RefreshToken))
	if err != nil {
		t.Fatal(err)
	}
	if s1.RefreshToken == s0.RefreshToken || s1.AccessToken == "" {
		t.Fatal("refresh must issue a new refresh token")
	}
	if actorOf(t, s1).SessionID != actorOf(t, s0).SessionID {
		t.Fatal("the sid must stay stable across rotation")
	}
	if !s1.RefreshExpiresAt.Equal(clockNow.Add(7 * 24 * time.Hour)) {
		t.Fatalf("expires = %v", s1.RefreshExpiresAt)
	}
	if _, err := h.svc.Refresh(t.Context(), refreshIn(s1.RefreshToken)); err != nil {
		t.Fatalf("the successor must work: %v", err)
	}
}

// TC-AUTH-107: presenting a consumed token revokes the whole family, sets
// the revoked-sid marker and publishes session_revoked.
func TestTC_AUTH_107_ReuseRevokesFamily(t *testing.T) {
	h := newHarness(t)
	s0 := h.register(t, "budi@example.com", domain.RoleSeeker)
	s1, err := h.svc.Refresh(t.Context(), refreshIn(s0.RefreshToken))
	if err != nil {
		t.Fatal(err)
	}
	// Past the concurrent-refresh grace, a replay is reuse.
	h.advance(h.cfg.RefreshReuseGrace)
	if _, err := h.svc.Refresh(t.Context(), refreshIn(s0.RefreshToken)); !errors.Is(err, domain.ErrSessionInvalid) {
		t.Fatalf("reuse: err = %v, want ErrSessionInvalid", err)
	}
	if _, err := h.svc.Refresh(t.Context(), refreshIn(s1.RefreshToken)); !errors.Is(err, domain.ErrSessionInvalid) {
		t.Fatalf("the successor must be revoked with its family: %v", err)
	}
	sid := actorOf(t, s0).SessionID
	if !h.revoker.Has(sid) {
		t.Fatal("the revoked-sid marker must be set")
	}
	evs := h.store.EventsOf("findme.auth.session_revoked.v1")
	if len(evs) != 1 {
		t.Fatalf("events = %+v", evs)
	}
	raw, _ := json.Marshal(evs[0].Data)
	var d map[string]string
	_ = json.Unmarshal(raw, &d)
	if d["sid"] != sid.String() || d["reason"] != "refresh_reuse" || d["user_id"] != s0.User.ID.String() {
		t.Fatalf("data = %s", raw)
	}
}

// TC-AUTH-107: two tabs refreshing with the same cookie at once must not log
// the user out. Within the grace the late request is refused with
// ErrRefreshInProgress, nothing is revoked and the winner's token keeps
// working.
func TestTC_AUTH_107_ConcurrentRefreshGrace(t *testing.T) {
	h := newHarness(t)
	s0 := h.register(t, "budi@example.com", domain.RoleSeeker)
	winner, err := h.svc.Refresh(t.Context(), refreshIn(s0.RefreshToken))
	if err != nil {
		t.Fatal(err)
	}
	h.advance(h.cfg.RefreshReuseGrace - time.Second)
	if _, err := h.svc.Refresh(t.Context(), refreshIn(s0.RefreshToken)); !errors.Is(err, domain.ErrRefreshInProgress) {
		t.Fatalf("err = %v, want ErrRefreshInProgress", err)
	}
	if h.revoker.Has(actorOf(t, s0).SessionID) || len(h.store.EventsOf("findme.auth.session_revoked.v1")) != 0 {
		t.Fatal("a concurrent refresh must not revoke the session")
	}
	if _, err := h.svc.Refresh(t.Context(), refreshIn(winner.RefreshToken)); err != nil {
		t.Fatalf("the winner's successor must still work: %v", err)
	}
}

func TestTC_AUTH_107_RefreshRejections(t *testing.T) {
	h := newHarness(t)
	s0 := h.register(t, "budi@example.com", domain.RoleSeeker)
	for _, tok := range []string{"", "unknown-token"} {
		if _, err := h.svc.Refresh(t.Context(), refreshIn(tok)); !errors.Is(err, domain.ErrSessionInvalid) {
			t.Fatalf("%q: err = %v", tok, err)
		}
	}
	h.advance(7*24*time.Hour + time.Second)
	if _, err := h.svc.Refresh(t.Context(), refreshIn(s0.RefreshToken)); !errors.Is(err, domain.ErrSessionInvalid) {
		t.Fatalf("expired: err = %v", err)
	}
}

func TestTC_AUTH_107_RefreshUnavailableAccount(t *testing.T) {
	h := newHarness(t)
	s0 := h.register(t, "budi@example.com", domain.RoleSeeker)
	h.setStatus(t, "budi@example.com", domain.StatusBanned)
	if _, err := h.svc.Refresh(t.Context(), refreshIn(s0.RefreshToken)); !errors.Is(err, domain.ErrAccountUnavailable) {
		t.Fatalf("err = %v, want ErrAccountUnavailable", err)
	}
}

// TC-AUTH-108: logout revokes the session of the sid, so its refresh token
// stops working, and publishes session_revoked with reason logout.
func TestTC_AUTH_108_Logout(t *testing.T) {
	h := newHarness(t)
	s0 := h.register(t, "budi@example.com", domain.RoleSeeker)
	other, _ := h.svc.Login(t.Context(), auth.LoginInput{Email: "budi@example.com", Password: "SecurePass123!"})
	if err := h.svc.Logout(t.Context(), actorOf(t, s0)); err != nil {
		t.Fatal(err)
	}
	if _, err := h.svc.Refresh(t.Context(), refreshIn(s0.RefreshToken)); !errors.Is(err, domain.ErrSessionInvalid) {
		t.Fatalf("refresh after logout: %v", err)
	}
	if !h.revoker.Has(actorOf(t, s0).SessionID) {
		t.Fatal("logout must set the revoked-sid marker")
	}
	if _, err := h.svc.Refresh(t.Context(), refreshIn(other.RefreshToken)); err != nil {
		t.Fatalf("other devices stay signed in: %v", err)
	}
	evs := h.store.EventsOf("findme.auth.session_revoked.v1")
	if len(evs) != 1 || !jsonHas(evs[0].Data, "reason", "logout") {
		t.Fatalf("events = %+v", evs)
	}
	if err := h.svc.Logout(t.Context(), actorOf(t, s0)); err != nil {
		t.Fatalf("a repeated logout is a no-op: %v", err)
	}
	if n := len(h.store.EventsOf("findme.auth.session_revoked.v1")); n != 1 {
		t.Fatalf("a repeated logout must not publish again: %d", n)
	}
}

// TC-AUTH-119: several devices hold independent sessions.
func TestTC_AUTH_119_MultiDeviceSessions(t *testing.T) {
	h := newHarness(t)
	s0 := h.register(t, "budi@example.com", domain.RoleSeeker)
	h.advance(time.Minute)
	s1, err := h.svc.Login(t.Context(), auth.LoginInput{Email: "budi@example.com", Password: "SecurePass123!", IP: "198.51.100.9", UserAgent: "phone"})
	if err != nil {
		t.Fatal(err)
	}
	h.advance(time.Minute)
	if _, err := h.svc.Refresh(t.Context(), refreshIn(s0.RefreshToken)); err != nil {
		t.Fatal(err)
	}
	list, err := h.svc.ListSessions(t.Context(), actorOf(t, s1))
	if err != nil || len(list) != 2 {
		t.Fatalf("sessions = %+v, %v", list, err)
	}
	if list[0].ID != actorOf(t, s1).SessionID || !list[0].Current || list[1].Current {
		t.Fatalf("newest first, current flagged: %+v", list)
	}
	if list[1].ID != actorOf(t, s0).SessionID || !list[1].CreatedAt.Equal(clockNow.Add(-2*time.Minute)) || !list[1].LastUsedAt.Equal(clockNow) {
		t.Fatalf("rotated session keeps its sign-in time: %+v", list[1])
	}
	// Another user's sessions are invisible.
	stranger := h.register(t, "siti@example.com", domain.RoleSeeker)
	if err := h.svc.RevokeSession(t.Context(), actorOf(t, stranger), actorOf(t, s0).SessionID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("IDOR: revoking another user's session must be 404: %v", err)
	}
	if err := h.svc.RevokeSession(t.Context(), actorOf(t, s1), actorOf(t, s0).SessionID); err != nil {
		t.Fatal(err)
	}
	if list, _ := h.svc.ListSessions(t.Context(), actorOf(t, s1)); len(list) != 1 {
		t.Fatalf("after revoke: %+v", list)
	}
	if err := h.svc.RevokeSession(t.Context(), actorOf(t, s1), uuid.New()); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown session: %v", err)
	}
}

// TC-AUTH-120: revoke-all signs out every other device, keeps the current
// one, sets every marker and publishes one event per session.
func TestTC_AUTH_120_RevokeAll(t *testing.T) {
	h := newHarness(t)
	cur := h.register(t, "budi@example.com", domain.RoleSeeker)
	var others []auth.Session
	for range 3 {
		s, err := h.svc.Login(t.Context(), auth.LoginInput{Email: "budi@example.com", Password: "SecurePass123!"})
		if err != nil {
			t.Fatal(err)
		}
		others = append(others, s)
	}
	n, err := h.svc.RevokeOtherSessions(t.Context(), actorOf(t, cur))
	if err != nil || n != 3 {
		t.Fatalf("revoked = %d, %v", n, err)
	}
	for _, s := range others {
		if !h.revoker.Has(actorOf(t, s).SessionID) {
			t.Fatal("every revoked sid needs a marker")
		}
		if _, err := h.svc.Refresh(t.Context(), refreshIn(s.RefreshToken)); !errors.Is(err, domain.ErrSessionInvalid) {
			t.Fatalf("revoked device still refreshes: %v", err)
		}
	}
	if h.revoker.Has(actorOf(t, cur).SessionID) {
		t.Fatal("the current session must stay")
	}
	if _, err := h.svc.Refresh(t.Context(), refreshIn(cur.RefreshToken)); err != nil {
		t.Fatalf("current session: %v", err)
	}
	evs := h.store.EventsOf("findme.auth.session_revoked.v1")
	if len(evs) != 3 || !jsonHas(evs[0].Data, "reason", "revoke_all") {
		t.Fatalf("events = %+v", evs)
	}
	if n, _ := h.svc.RevokeOtherSessions(t.Context(), actorOf(t, cur)); n != 0 {
		t.Fatalf("second revoke-all = %d", n)
	}
}

func jsonHas(data any, key, want string) bool {
	raw, _ := json.Marshal(data)
	var d map[string]any
	_ = json.Unmarshal(raw, &d)
	return d[key] == want
}
