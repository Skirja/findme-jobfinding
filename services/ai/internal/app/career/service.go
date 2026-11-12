package career

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// Service runs the career guide.
type Service struct{ d Deps }

// New builds a Service.
func New(d Deps) *Service {
	if d.Clock == nil {
		d.Clock = time.Now
	}
	if d.Logger == nil {
		d.Logger = slog.Default()
	}
	return &Service{d: d}
}

// Page is one page of career paths.
type Page struct {
	Items   []domain.CareerPath
	Total   int64
	Page    int
	PerPage int
}

func seekerOnly(a domain.Actor) error {
	if a.Role != domain.RoleSeeker {
		return domain.ErrRoleNotAllowed
	}
	return nil
}

// prepare checks the caller and the target role and reads the profile
// skills (an unreachable User is domain.ErrUnavailable: the guide is about
// the gap, so it cannot run without them).
func (s *Service) prepare(ctx context.Context, a domain.Actor, role string) (string, []domain.CurrentSkill, error) {
	if err := seekerOnly(a); err != nil {
		return "", nil, err
	}
	role, err := domain.NormalizeTargetRole(role)
	if err != nil {
		return "", nil, err
	}
	skills, err := s.d.Profiles.Skills(ctx, a.UserID)
	if err != nil {
		return "", nil, err
	}
	cur := make([]domain.CurrentSkill, 0, len(skills))
	for _, sk := range skills {
		cur = append(cur, domain.CurrentSkill{Name: sk.Name, Level: sk.Level})
	}
	return role, cur, nil
}

func hasSkill(cur []domain.CurrentSkill, name string) bool {
	for _, c := range cur {
		if strings.EqualFold(strings.TrimSpace(c.Name), name) {
			return true
		}
	}
	return false
}

// Guide generates and stores a career path for a target role (FR-621–FR-625).
func (s *Service) Guide(ctx context.Context, a domain.Actor, role string, lang domain.Language) (domain.CareerPath, error) {
	role, cur, err := s.prepare(ctx, a, role)
	if err != nil {
		return domain.CareerPath{}, err
	}
	p, err := buildPrompt(domain.PromptCareerGuide, guideSchema, guideSystem, role, cur, lang)
	if err != nil {
		return domain.CareerPath{}, err
	}
	raw, err := s.d.LLM.Generate(ctx, p)
	if err != nil {
		return domain.CareerPath{}, err
	}
	var ans guideAnswer
	if err := json.Unmarshal(raw, &ans); err != nil {
		return domain.CareerPath{}, fmt.Errorf("%w: %w", domain.ErrLLMFailed, err)
	}
	gaps := []domain.GapSkill{}
	for _, r := range cleanRequired(ans.RequiredSkills) {
		if !hasSkill(cur, r.Name) {
			gaps = append(gaps, domain.GapSkill{Name: r.Name, Priority: r.Priority, EstimatedTime: r.EstimatedTime})
		}
	}
	steps := []domain.PathStep{}
	for _, st := range ans.SuggestedPath {
		st.Title, st.Description, st.EstimatedTime = clip(st.Title, maxTitleLen), clip(st.Description, maxDescLen), clip(st.EstimatedTime, maxTimeLen)
		if st.Title == "" || len(steps) >= maxSteps {
			continue
		}
		steps = append(steps, domain.PathStep{
			Step: len(steps) + 1, Title: st.Title, Description: st.Description,
			Resources: cleanResources(st.Resources, maxStepResources), EstimatedTime: st.EstimatedTime,
		})
	}
	if len(steps) == 0 {
		return domain.CareerPath{}, fmt.Errorf("%w: career guide without steps", domain.ErrLLMFailed)
	}
	id, err := uuid.NewV7()
	if err != nil {
		return domain.CareerPath{}, err
	}
	out := domain.CareerPath{
		ID: id, UserID: a.UserID, TargetRole: role, CurrentSkills: cur, GapSkills: gaps, SuggestedPath: steps,
		Resources: cleanResources(ans.Resources, maxResources), Language: lang, RawResponse: string(raw),
		GeneratedAt: s.d.Clock().UTC().Truncate(time.Microsecond),
	}
	if err := s.d.Store.SaveCareerPath(ctx, out); err != nil {
		return domain.CareerPath{}, err
	}
	return out, nil
}

// SkillGap analyzes the skill gap for a target role without storing it
// (API.md §9.4). matched_percentage is 100 × matched / required, one
// decimal.
func (s *Service) SkillGap(ctx context.Context, a domain.Actor, role string, lang domain.Language) (domain.SkillGap, error) {
	role, cur, err := s.prepare(ctx, a, role)
	if err != nil {
		return domain.SkillGap{}, err
	}
	p, err := buildPrompt(domain.PromptSkillGap, gapSchema, gapSystem, role, cur, lang)
	if err != nil {
		return domain.SkillGap{}, err
	}
	raw, err := s.d.LLM.Generate(ctx, p)
	if err != nil {
		return domain.SkillGap{}, err
	}
	var ans gapAnswer
	if err := json.Unmarshal(raw, &ans); err != nil {
		return domain.SkillGap{}, fmt.Errorf("%w: %w", domain.ErrLLMFailed, err)
	}
	out := domain.SkillGap{TargetRole: role, CurrentSkills: []string{}, RequiredSkills: []string{}, GapSkills: []domain.SkillGapItem{}}
	for _, c := range cur {
		out.CurrentSkills = append(out.CurrentSkills, c.Name)
	}
	matched := 0
	for _, r := range cleanRequired(ans.RequiredSkills) {
		out.RequiredSkills = append(out.RequiredSkills, r.Name)
		if hasSkill(cur, r.Name) {
			matched++
			continue
		}
		out.GapSkills = append(out.GapSkills, domain.SkillGapItem{Skill: r.Name, Priority: r.Priority, EstimatedTime: r.EstimatedTime})
	}
	if n := len(out.RequiredSkills); n > 0 {
		out.MatchedPercentage = math.Round(1000*float64(matched)/float64(n)) / 10
	}
	return out, nil
}

// List pages through the caller's career paths, newest first (FR-625).
func (s *Service) List(ctx context.Context, a domain.Actor, page, perPage int) (Page, error) {
	if err := seekerOnly(a); err != nil {
		return Page{}, err
	}
	page, perPage = max(page, 1), max(perPage, 1)
	items, total, err := s.d.Store.ListCareerPaths(ctx, a.UserID, perPage, (page-1)*perPage)
	if err != nil {
		return Page{}, err
	}
	return Page{Items: items, Total: total, Page: page, PerPage: perPage}, nil
}

// Get returns one of the caller's career paths (FR-625).
func (s *Service) Get(ctx context.Context, a domain.Actor, id uuid.UUID) (domain.CareerPath, error) {
	if err := seekerOnly(a); err != nil {
		return domain.CareerPath{}, err
	}
	return s.d.Store.GetCareerPath(ctx, a.UserID, id)
}

// Job statuses and visibilities read for a skill gap against a job.
const (
	jobStatusActive      = "active"
	visibilityCampusOnly = "campus_only"
)

// gapEstimate is the fixed learning-time estimate of a job's missing skill:
// the job names no durations, so required skills get 4 weeks and
// nice-to-have ones 2 (ADR-0025 §13).
func gapEstimate(p domain.Priority, lang domain.Language) string {
	switch {
	case p == domain.PriorityHigh && lang == domain.LangEN:
		return "4 weeks"
	case p == domain.PriorityHigh:
		return "4 minggu"
	case lang == domain.LangEN:
		return "2 weeks"
	}
	return "2 minggu"
}

// SkillGapForJob analyzes the gap between the caller's profile skills and
// the skills of one job (FR-621, ADR-0025 §13): required skills are high
// priority, nice-to-have ones medium. A job that is unknown, not active, or
// campus-only for a campus that did not verify the caller is
// domain.ErrNotFound. No LLM is called and nothing is stored.
func (s *Service) SkillGapForJob(ctx context.Context, a domain.Actor, jobID uuid.UUID, lang domain.Language) (domain.SkillGap, error) {
	if err := seekerOnly(a); err != nil {
		return domain.SkillGap{}, err
	}
	job, err := s.d.Jobs.TargetJob(ctx, jobID)
	if err != nil {
		return domain.SkillGap{}, err
	}
	if job.Status != jobStatusActive {
		return domain.SkillGap{}, domain.ErrNotFound
	}
	if job.Visibility == visibilityCampusOnly {
		verified, err := s.d.Campuses.VerifiedCampuses(ctx, a.UserID)
		if err != nil {
			return domain.SkillGap{}, err
		}
		if !slices.Contains(verified, job.Audience) {
			return domain.SkillGap{}, domain.ErrNotFound
		}
	}
	names, err := s.d.Skills.Names(ctx, slices.Concat(job.Required, job.Nice))
	if err != nil {
		return domain.SkillGap{}, err
	}
	skills, err := s.d.Profiles.Skills(ctx, a.UserID)
	if err != nil {
		return domain.SkillGap{}, err
	}
	cur := make([]domain.CurrentSkill, len(skills))
	out := domain.SkillGap{TargetRole: job.Title, CurrentSkills: make([]string, len(skills)), RequiredSkills: []string{}, GapSkills: []domain.SkillGapItem{}}
	for i, sk := range skills {
		cur[i] = domain.CurrentSkill{Name: sk.Name, Level: sk.Level}
		out.CurrentSkills[i] = sk.Name
	}
	seen := map[uuid.UUID]bool{}
	matched := 0
	for _, list := range []struct {
		ids      []uuid.UUID
		priority domain.Priority
	}{{job.Required, domain.PriorityHigh}, {job.Nice, domain.PriorityMedium}} {
		for _, id := range list.ids {
			name, ok := names[id]
			if !ok || seen[id] {
				continue
			}
			seen[id] = true
			out.RequiredSkills = append(out.RequiredSkills, name)
			if hasSkill(cur, name) {
				matched++
				continue
			}
			out.GapSkills = append(out.GapSkills, domain.SkillGapItem{Skill: name, Priority: list.priority, EstimatedTime: gapEstimate(list.priority, lang)})
		}
	}
	if n := len(out.RequiredSkills); n > 0 {
		out.MatchedPercentage = math.Round(1000*float64(matched)/float64(n)) / 10
	}
	return out, nil
}
