package httptransport

import (
	"context"

	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/user/internal/transport/http/gen"
)

// ListEducations implements GET /users/profile/educations.
func (s *Server) ListEducations(ctx context.Context, _ gen.ListEducationsRequestObject) (gen.ListEducationsResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	list, err := s.svc.ListEducations(ctx, a)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.ListEducations200JSONResponse{Success: true, Data: mapSlice(list, toEducation)}, nil
}

// CreateEducation implements POST /users/profile/educations.
func (s *Server) CreateEducation(ctx context.Context, req gen.CreateEducationRequestObject) (gen.CreateEducationResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	b := req.Body
	e, err := s.svc.CreateEducation(ctx, a, domain.EducationFields{
		Institution: b.Institution, Degree: string(b.Degree), FieldOfStudy: optStr(b.FieldOfStudy), GPA: optStr(b.Gpa),
		StartDate: b.StartDate.Time, EndDate: optDate(b.EndDate), IsCurrent: b.IsCurrent, Description: optStr(b.Description),
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.CreateEducation201JSONResponse{Success: true, Data: toEducation(e)}, nil
}

// UpdateEducation implements PATCH /users/profile/educations/{id}.
func (s *Server) UpdateEducation(ctx context.Context, req gen.UpdateEducationRequestObject) (gen.UpdateEducationResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	b := req.Body
	e, err := s.svc.UpdateEducation(ctx, a, req.Id, func(f *domain.EducationFields) {
		if b.Institution != nil {
			f.Institution = *b.Institution
		}
		if b.Degree != nil {
			f.Degree = string(*b.Degree)
		}
		if b.StartDate != nil {
			f.StartDate = b.StartDate.Time
		}
		if b.IsCurrent != nil {
			f.IsCurrent = *b.IsCurrent
		}
		patchStr(&f.FieldOfStudy, b.FieldOfStudy)
		patchStr(&f.GPA, b.Gpa)
		patchStr(&f.Description, b.Description)
		patchDate(&f.EndDate, b.EndDate)
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.UpdateEducation200JSONResponse{Success: true, Data: toEducation(e)}, nil
}

// DeleteEducation implements DELETE /users/profile/educations/{id}.
func (s *Server) DeleteEducation(ctx context.Context, req gen.DeleteEducationRequestObject) (gen.DeleteEducationResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.svc.DeleteEducation(ctx, a, req.Id); err != nil {
		return nil, mapErr(err)
	}
	return gen.DeleteEducation200JSONResponse{DeletedJSONResponse: deletedOK()}, nil
}

// ListExperiences implements GET /users/profile/experiences.
func (s *Server) ListExperiences(ctx context.Context, _ gen.ListExperiencesRequestObject) (gen.ListExperiencesResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	list, err := s.svc.ListExperiences(ctx, a)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.ListExperiences200JSONResponse{Success: true, Data: mapSlice(list, toExperience)}, nil
}

// CreateExperience implements POST /users/profile/experiences.
func (s *Server) CreateExperience(ctx context.Context, req gen.CreateExperienceRequestObject) (gen.CreateExperienceResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	b := req.Body
	f := domain.ExperienceFields{
		CompanyName: b.CompanyName, Position: b.Position, EmploymentType: string(b.EmploymentType), StartDate: b.StartDate.Time,
		EndDate: optDate(b.EndDate), IsCurrent: b.IsCurrent, Description: optStr(b.Description),
	}
	if b.Achievements != nil {
		f.Achievements = *b.Achievements
	}
	e, err := s.svc.CreateExperience(ctx, a, f)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.CreateExperience201JSONResponse{Success: true, Data: toExperience(e)}, nil
}

// UpdateExperience implements PATCH /users/profile/experiences/{id}.
func (s *Server) UpdateExperience(ctx context.Context, req gen.UpdateExperienceRequestObject) (gen.UpdateExperienceResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	b := req.Body
	e, err := s.svc.UpdateExperience(ctx, a, req.Id, func(f *domain.ExperienceFields) {
		if b.CompanyName != nil {
			f.CompanyName = *b.CompanyName
		}
		if b.Position != nil {
			f.Position = *b.Position
		}
		if b.EmploymentType != nil {
			f.EmploymentType = string(*b.EmploymentType)
		}
		if b.StartDate != nil {
			f.StartDate = b.StartDate.Time
		}
		if b.IsCurrent != nil {
			f.IsCurrent = *b.IsCurrent
		}
		if b.Achievements != nil {
			f.Achievements = *b.Achievements
		}
		patchStr(&f.Description, b.Description)
		patchDate(&f.EndDate, b.EndDate)
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.UpdateExperience200JSONResponse{Success: true, Data: toExperience(e)}, nil
}

// DeleteExperience implements DELETE /users/profile/experiences/{id}.
func (s *Server) DeleteExperience(ctx context.Context, req gen.DeleteExperienceRequestObject) (gen.DeleteExperienceResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.svc.DeleteExperience(ctx, a, req.Id); err != nil {
		return nil, mapErr(err)
	}
	return gen.DeleteExperience200JSONResponse{DeletedJSONResponse: deletedOK()}, nil
}

// ListPortfolios implements GET /users/profile/portfolios.
func (s *Server) ListPortfolios(ctx context.Context, _ gen.ListPortfoliosRequestObject) (gen.ListPortfoliosResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	list, err := s.svc.ListPortfolios(ctx, a)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.ListPortfolios200JSONResponse{Success: true, Data: mapSlice(list, toPortfolio)}, nil
}

// CreatePortfolio implements POST /users/profile/portfolios.
func (s *Server) CreatePortfolio(ctx context.Context, req gen.CreatePortfolioRequestObject) (gen.CreatePortfolioResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	b := req.Body
	p, err := s.svc.CreatePortfolio(ctx, a, domain.PortfolioFields{
		Title: b.Title, URL: b.Url, Type: string(b.Type), Description: optStr(b.Description),
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.CreatePortfolio201JSONResponse{Success: true, Data: toPortfolio(p)}, nil
}

// UpdatePortfolio implements PATCH /users/profile/portfolios/{id}.
func (s *Server) UpdatePortfolio(ctx context.Context, req gen.UpdatePortfolioRequestObject) (gen.UpdatePortfolioResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	b := req.Body
	p, err := s.svc.UpdatePortfolio(ctx, a, req.Id, func(f *domain.PortfolioFields) {
		if b.Title != nil {
			f.Title = *b.Title
		}
		if b.Url != nil {
			f.URL = *b.Url
		}
		if b.Type != nil {
			f.Type = string(*b.Type)
		}
		patchStr(&f.Description, b.Description)
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.UpdatePortfolio200JSONResponse{Success: true, Data: toPortfolio(p)}, nil
}

// DeletePortfolio implements DELETE /users/profile/portfolios/{id}.
func (s *Server) DeletePortfolio(ctx context.Context, req gen.DeletePortfolioRequestObject) (gen.DeletePortfolioResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.svc.DeletePortfolio(ctx, a, req.Id); err != nil {
		return nil, mapErr(err)
	}
	return gen.DeletePortfolio200JSONResponse{DeletedJSONResponse: deletedOK()}, nil
}
