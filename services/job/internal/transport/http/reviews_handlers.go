package httptransport

import (
	"context"
	"errors"
	"net/http"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/httpx"

	"github.com/Skirja/findme-jobfinding/services/job/internal/app/reviews"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/job/internal/transport/http/gen"
)

// Company reviews (API.md §6.2, FR-1101-FR-1103, S20, ADR-0032).

const (
	msgNotReviewer     = "Only people who interned or worked at this company can review it"
	msgAlreadyReviewed = "you have already reviewed this company"
)

// mapReviewErr is mapErr with the review messages for a seeker without an
// offered application and for a second review (ADR-0032 §1, §2).
func mapReviewErr(err error) error {
	switch {
	case errors.Is(err, domain.ErrForbidden):
		return httpx.NewError(http.StatusForbidden, httpx.CodeForbidden, msgNotReviewer)
	case errors.Is(err, domain.ErrDuplicate):
		return httpx.NewError(http.StatusConflict, httpx.CodeDuplicateResource, msgAlreadyReviewed)
	}
	return mapErr(err)
}

func publicReview(r reviews.Review) gen.PublicCompanyReview {
	return gen.PublicCompanyReview{
		Id: r.ID, Title: nval(r.Title), Body: r.Body, CreatedAt: r.CreatedAt,
		RatingOverall: ratingOut(r.Ratings.Overall), RatingCulture: ratingOut(r.Ratings.Culture),
		RatingCompensation: ratingOut(r.Ratings.Compensation), RatingWorkLifeBalance: ratingOut(r.Ratings.WorkLifeBalance),
	}
}

func reviewSummary(s reviews.Summary) gen.CompanyReviewSummary {
	d := s.Distribution
	return gen.CompanyReviewSummary{
		Count:                  s.Count,
		AverageOverall:         nval(s.AverageOverall),
		AverageCulture:         nval(s.AverageCulture),
		AverageCompensation:    nval(s.AverageCompensation),
		AverageWorkLifeBalance: nval(s.AverageWorkLifeBalance),
		Distribution:           gen.ReviewRatingDistribution{N1: d[0], N2: d[1], N3: d[2], N4: d[3], N5: d[4]},
	}
}

// ListOrganizationReviews implements gen.StrictServerInterface.
func (s *Server) ListOrganizationReviews(ctx context.Context, req gen.ListOrganizationReviewsRequestObject) (gen.ListOrganizationReviewsResponseObject, error) {
	page, perPage := orDefault(req.Params.Page, 1), orDefault(req.Params.PerPage, 10)
	res, err := s.reviews.List(ctx, req.OrganizationId, int(perPage), (int(page)-1)*int(perPage))
	if err != nil {
		return nil, mapReviewErr(err)
	}
	items := make([]gen.PublicCompanyReview, len(res.Reviews))
	for i, r := range res.Reviews {
		items[i] = publicReview(r)
	}
	return gen.ListOrganizationReviews200JSONResponse(gen.OrganizationReviewListEnvelope{
		Success: true,
		Data:    gen.OrganizationReviews{Summary: reviewSummary(res.Summary), Reviews: items},
		Meta: gen.PageMeta{
			Page: page, PerPage: perPage, Total: res.Summary.Count, TotalPages: totalPages(res.Summary.Count, perPage),
		},
	}), nil
}

// CreateOrganizationReview implements gen.StrictServerInterface.
func (s *Server) CreateOrganizationReview(ctx context.Context, req gen.CreateOrganizationReviewRequestObject) (gen.CreateOrganizationReviewResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	if req.Body == nil {
		return nil, httpx.NewError(http.StatusBadRequest, httpx.CodeInvalidRequest, "missing body")
	}
	b := req.Body
	r, err := s.reviews.Create(ctx, reviews.Actor{UserID: a.UserID, Role: a.Role}, req.OrganizationId, reviews.CreateInput{
		Ratings: reviews.Ratings{
			Overall: int(b.RatingOverall), Culture: int(b.RatingCulture), Compensation: int(b.RatingCompensation),
			WorkLifeBalance: int(b.RatingWorkLifeBalance),
		},
		Title: optional(b.Title),
		Body:  b.Body,
	})
	if err != nil {
		return nil, mapReviewErr(err)
	}
	return gen.CreateOrganizationReview201JSONResponse(gen.MyCompanyReviewEnvelope{
		Success: true,
		Data: gen.MyCompanyReview{
			Id: r.ID, OrganizationId: r.OrganizationID, Title: nval(r.Title), Body: r.Body,
			RatingOverall: ratingOut(r.Ratings.Overall), RatingCulture: ratingOut(r.Ratings.Culture),
			RatingCompensation: ratingOut(r.Ratings.Compensation), RatingWorkLifeBalance: ratingOut(r.Ratings.WorkLifeBalance),
			Status: gen.CompanyReviewStatus(r.Status), CreatedAt: r.CreatedAt,
		},
	}), nil
}

// ratingOut narrows a 1-5 rating for the response.
func ratingOut(v int) int32 {
	switch {
	case v < 0:
		return 0
	case v > 5:
		return 5
	}
	return int32(v)
}
