package uploadticket_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/uploadticket"
)

type ticket struct {
	Key    string    `json:"key"`
	UserID uuid.UUID `json:"user_id"`
	Kind   string    `json:"kind"`
}

func (t ticket) TicketOwner() uuid.UUID { return t.UserID }
func (t ticket) TicketKey() string      { return t.Key }

var errMissing = errors.New("missing")

type store interface {
	Put(ctx context.Context, t ticket, ttl time.Duration) error
	Peek(ctx context.Context, userID uuid.UUID, key string) (ticket, error)
	Take(ctx context.Context, userID uuid.UUID, key string) (ticket, error)
}

// exercise checks the shared semantics: owner-scoped, peek keeps, take
// consumes once.
func exercise(t *testing.T, s store) {
	t.Helper()
	ctx := t.Context()
	owner, other := uuid.New(), uuid.New()
	tk := ticket{Key: "svc/upload/logo/1", UserID: owner, Kind: "logo"}
	if err := s.Put(ctx, tk, time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Peek(ctx, other, tk.Key); !errors.Is(err, errMissing) {
		t.Fatalf("other user peek = %v", err)
	}
	got, err := s.Peek(ctx, owner, tk.Key)
	if err != nil || got != tk {
		t.Fatalf("peek = %+v %v", got, err)
	}
	if got, err = s.Take(ctx, owner, tk.Key); err != nil || got != tk {
		t.Fatalf("take = %+v %v", got, err)
	}
	if _, err := s.Take(ctx, owner, tk.Key); !errors.Is(err, errMissing) {
		t.Fatalf("second take = %v", err)
	}
}

func TestMemory(t *testing.T) {
	exercise(t, uploadticket.NewMemory[ticket](errMissing))
}
