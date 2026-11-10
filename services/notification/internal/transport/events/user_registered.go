package eventstransport

import (
	"context"
	"encoding/json"
	"net/mail"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/notify"
)

// SubjectUserRegistered builds the contact projection and the welcome
// (API.md §14).
const SubjectUserRegistered = "findme.user.registered.v1"

type userRegistered struct {
	UserID   uuid.UUID `json:"user_id"`
	Email    string    `json:"email"`
	FullName string    `json:"full_name"`
	Role     string    `json:"role"`
}

var roles = map[string]bool{"seeker": true, "employer": true, "campus": true, "admin": true}

// UserRegisteredHandler applies findme.user.registered.v1 in the
// consumer's transaction. Malformed data is permanent (DLQ).
func UserRegisteredHandler(svc *notify.Service, store Binder) natsx.Handler {
	return func(ctx context.Context, tx pgx.Tx, ev natsx.Event) error {
		var d userRegistered
		if err := json.Unmarshal(ev.Data, &d); err != nil || d.UserID == uuid.Nil || !roles[d.Role] || !plainAddress(d.Email) {
			return malformed(SubjectUserRegistered)
		}
		return svc.OnUserRegistered(ctx, store.Bind(tx), ev.ID, notify.Registration{
			UserID: d.UserID, Email: d.Email, FullName: d.FullName, Role: d.Role,
		})
	}
}

// plainAddress accepts one bare address of at most 255 bytes.
func plainAddress(raw string) bool {
	a, err := mail.ParseAddress(raw)
	return err == nil && a.Name == "" && a.Address == raw && len(raw) <= 255
}
