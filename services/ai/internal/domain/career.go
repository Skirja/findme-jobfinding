package domain

import (
	"time"

	"github.com/google/uuid"
)

// CurrentSkill is a skill already on the seeker's profile (FR-622).
type CurrentSkill struct {
	Name  string `json:"name"`
	Level string `json:"level"`
}

// GapSkill is a skill the target role needs that the profile lacks
// (FR-622).
type GapSkill struct {
	Name          string   `json:"name"`
	Priority      Priority `json:"priority"`
	EstimatedTime string   `json:"estimated_time"`
}

// ResourceType classifies a learning resource (FR-624).
type ResourceType string

// Resource types.
const (
	ResourceCourse  ResourceType = "course"
	ResourceBook    ResourceType = "book"
	ResourceDoc     ResourceType = "doc"
	ResourceArticle ResourceType = "article"
	ResourceVideo   ResourceType = "video"
)

// Resource is a learning resource (FR-624).
type Resource struct {
	Type  ResourceType `json:"type"`
	Title string       `json:"title"`
	URL   string       `json:"url"`
}

// PathStep is one step of a suggested career path (FR-623).
type PathStep struct {
	Step          int        `json:"step"`
	Title         string     `json:"title"`
	Description   string     `json:"description"`
	Resources     []Resource `json:"resources"`
	EstimatedTime string     `json:"estimated_time"`
}

// CareerPath is one stored career guide (ERD §9.2).
type CareerPath struct {
	ID            uuid.UUID
	UserID        uuid.UUID
	TargetRole    string
	CurrentSkills []CurrentSkill
	GapSkills     []GapSkill
	SuggestedPath []PathStep
	Resources     []Resource
	Language      Language
	// RawResponse is the LLM answer, kept 90 days (ERD §15).
	RawResponse string
	GeneratedAt time.Time
}

// SkillGapItem is one missing skill of a skill gap analysis.
type SkillGapItem struct {
	Skill         string
	Priority      Priority
	EstimatedTime string
}

// SkillGap is a skill gap analysis (API.md §9.4); it is not stored.
type SkillGap struct {
	TargetRole        string
	CurrentSkills     []string
	RequiredSkills    []string
	GapSkills         []SkillGapItem
	MatchedPercentage float64
}
