package career

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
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
