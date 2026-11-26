package user_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	userv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/user/v1"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/user"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

type fakeProfiles struct {
	userv1.ProfileServiceClient
	asked []string
	dead  bool
	users []*userv1.UserSummary
	err   error
}

func (f *fakeProfiles) GetUserSummaries(ctx context.Context, in *userv1.GetUserSummariesRequest, _ ...grpc.CallOption) (*userv1.GetUserSummariesResponse, error) {
	_, f.dead = ctx.Deadline()
	f.asked = in.GetUserIds()
	if f.err != nil {
		return nil, f.err
	}
	return userv1.GetUserSummariesResponse_builder{Users: f.users}.Build(), nil
}

// TestTC_UX_602_UserTargetClient (H-11): the user target lookup calls User
// GetUserSummaries with the ids, with a deadline, and maps the name; a
// malformed id or a failed call is an error.
func TestTC_UX_602_UserTargetClient(t *testing.T) {
	a, b := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	p := &fakeProfiles{users: []*userv1.UserSummary{
		userv1.UserSummary_builder{UserId: proto.String(a.String()), FullName: proto.String("Sari Dewi"), Role: proto.String("seeker")}.Build(),
		userv1.UserSummary_builder{UserId: proto.String(b.String()), Role: proto.String("employer")}.Build(),
	}}
	c := user.Client{Profiles: p}
	got, err := c.UserSummaries(context.Background(), []uuid.UUID{a, b})
	if err != nil || len(got) != 2 || got[0] != (domain.UserSummary{ID: a, FullName: "Sari Dewi"}) || got[1] != (domain.UserSummary{ID: b}) {
		t.Fatalf("users = %+v %v", got, err)
	}
	if len(p.asked) != 2 || p.asked[0] != a.String() || !p.dead {
		t.Fatalf("asked = %v deadline %v", p.asked, p.dead)
	}
	p.err = status.Error(codes.Unavailable, "down")
	if _, err := c.UserSummaries(context.Background(), []uuid.UUID{a}); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("err = %v", err)
	}
	p.err = nil
	p.users = []*userv1.UserSummary{userv1.UserSummary_builder{UserId: proto.String("x")}.Build()}
	if _, err := c.UserSummaries(context.Background(), []uuid.UUID{a}); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("bad id err = %v", err)
	}
}
