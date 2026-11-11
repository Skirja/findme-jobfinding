// Package directory reads participant display data from User and Job over
// gRPC (User GetUserSummaries; Job GetOrganizationSummaries,
// GetJobSummaries, GetMemberOrganization; TDD §4.2, ADR-0023), with a
// 10-minute Valkey cache of the summaries.
package directory

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	jobv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/job/v1"
	userv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/user/v1"
	redisadapter "github.com/Skirja/findme-jobfinding/services/chat/internal/adapter/redis"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/app/chat"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/domain"
)

// batch is the most ids one summaries call takes.
const batch = 100

// timeout is the default deadline of an internal call (TDD §4.2).
const timeout = 2 * time.Second

// Cache key prefixes.
const (
	userPrefix = "chat:cache:user:"
	orgPrefix  = "chat:cache:org:"
	jobPrefix  = "chat:cache:job:"
)

// Directory implements chat.Directory.
type Directory struct {
	UserClient userv1.ProfileServiceClient
	OrgClient  jobv1.OrganizationServiceClient
	JobClient  jobv1.JobServiceClient
	Cache      redisadapter.Cache
}

var _ chat.Directory = Directory{}

func unavailable(err error) error { return fmt.Errorf("%w: %w", domain.ErrUnavailable, err) }

func strs(ids []uuid.UUID) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = id.String()
	}
	return out
}

func unique(ids []uuid.UUID) []uuid.UUID {
	seen := map[uuid.UUID]bool{}
	out := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

// cached reads ids from the cache, fetches the misses in batches and
// caches what was found.
func cached[T any](ctx context.Context, c redisadapter.Cache, prefix string, ids []uuid.UUID,
	fetch func(ctx context.Context, part []uuid.UUID) (map[uuid.UUID]T, error),
) (map[uuid.UUID]T, error) {
	out, misses := redisadapter.GetMany[T](ctx, c, prefix, unique(ids))
	fresh := map[uuid.UUID]T{}
	for start := 0; start < len(misses); start += batch {
		part := misses[start:min(start+batch, len(misses))]
		cctx, cancel := context.WithTimeout(ctx, timeout)
		got, err := fetch(cctx, part)
		cancel()
		if err != nil {
			return nil, unavailable(err)
		}
		for k, v := range got {
			fresh[k] = v
			out[k] = v
		}
	}
	redisadapter.PutMany(ctx, c, prefix, fresh)
	return out, nil
}

// Users implements chat.Directory.
func (d Directory) Users(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]chat.UserSummary, error) {
	return cached(ctx, d.Cache, userPrefix, ids, func(ctx context.Context, part []uuid.UUID) (map[uuid.UUID]chat.UserSummary, error) {
		req := &userv1.GetUserSummariesRequest{}
		req.SetUserIds(strs(part))
		res, err := d.UserClient.GetUserSummaries(ctx, req)
		if err != nil {
			return nil, err
		}
		out := map[uuid.UUID]chat.UserSummary{}
		for _, u := range res.GetUsers() {
			id, err := uuid.Parse(u.GetUserId())
			if err != nil {
				return nil, err
			}
			out[id] = chat.UserSummary{ID: id, FullName: u.GetFullName(), AvatarKey: u.GetAvatarObjectKey(), Role: u.GetRole()}
		}
		return out, nil
	})
}

// Organizations implements chat.Directory.
func (d Directory) Organizations(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]chat.OrganizationSummary, error) {
	return cached(ctx, d.Cache, orgPrefix, ids, func(ctx context.Context, part []uuid.UUID) (map[uuid.UUID]chat.OrganizationSummary, error) {
		req := &jobv1.GetOrganizationSummariesRequest{}
		req.SetOrganizationIds(strs(part))
		res, err := d.OrgClient.GetOrganizationSummaries(ctx, req)
		if err != nil {
			return nil, err
		}
		out := map[uuid.UUID]chat.OrganizationSummary{}
		for _, o := range res.GetOrganizations() {
			id, err := uuid.Parse(o.GetOrganizationId())
			if err != nil {
				return nil, err
			}
			out[id] = chat.OrganizationSummary{ID: id, Name: o.GetName(), LogoKey: o.GetLogoObjectKey(), Type: o.GetType()}
		}
		return out, nil
	})
}

// Jobs implements chat.Directory.
func (d Directory) Jobs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]chat.JobSummary, error) {
	return cached(ctx, d.Cache, jobPrefix, ids, func(ctx context.Context, part []uuid.UUID) (map[uuid.UUID]chat.JobSummary, error) {
		req := &jobv1.GetJobSummariesRequest{}
		req.SetJobIds(strs(part))
		res, err := d.JobClient.GetJobSummaries(ctx, req)
		if err != nil {
			return nil, err
		}
		out := map[uuid.UUID]chat.JobSummary{}
		for _, j := range res.GetJobs() {
			id, err := uuid.Parse(j.GetJobId())
			if err != nil {
				return nil, err
			}
			org, err := uuid.Parse(j.GetOrganizationId())
			if err != nil {
				return nil, err
			}
			out[id] = chat.JobSummary{ID: id, OrganizationID: org, Title: j.GetTitle(), Slug: j.GetSlug(), Status: j.GetStatus()}
		}
		return out, nil
	})
}

// MemberOrganization implements chat.Directory; it is not cached, since a
// conversation's organization is decided once, at creation.
func (d Directory) MemberOrganization(ctx context.Context, user uuid.UUID) (chat.MemberOrganization, error) {
	req := &jobv1.GetMemberOrganizationRequest{}
	req.SetUserId(user.String())
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	res, err := d.OrgClient.GetMemberOrganization(cctx, req)
	if status.Code(err) == codes.NotFound {
		return chat.MemberOrganization{}, domain.ErrNotFound
	}
	if err != nil {
		return chat.MemberOrganization{}, unavailable(err)
	}
	id, err := uuid.Parse(res.GetOrganizationId())
	if err != nil {
		return chat.MemberOrganization{}, unavailable(err)
	}
	return chat.MemberOrganization{ID: id, Type: res.GetType()}, nil
}
