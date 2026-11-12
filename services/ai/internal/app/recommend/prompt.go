package recommend

import (
	"encoding/json"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// Semantic assist limits (ADR-0025 §3).
const (
	semanticCandidates = 20
	semanticDescLen    = 400
	semanticRuleShare  = 0.8
	semanticLLMShare   = 0.2
	semanticReasonMin  = 70
)

// jobMatchSchema is the JSON Schema of the job_match answer. The relevance
// range is enforced in code, so the schema stays within the subset strict
// providers accept.
var jobMatchSchema = []byte(`{
  "type": "object",
  "additionalProperties": false,
  "required": ["matches"],
  "properties": {
    "matches": {
      "type": "array",
      "items": {
        "type": "object",
        "additionalProperties": false,
        "required": ["job_id", "relevance"],
        "properties": {
          "job_id": {"type": "string"},
          "relevance": {"type": "integer"}
        }
      }
    }
  }
}`)

const jobMatchSystem = `You rate how well internship and entry-level jobs fit a job seeker in Indonesia.
For every job in the input return its job_id and a relevance from 0 (unrelated) to 100 (ideal fit),
judging the meaning of the seeker's headline, positions, fields of study, skills and preferred industries against the job's
title, description and skills, not exact word overlap. Return every job exactly once and nothing else.`

type jobMatchProfile struct {
	Headline       string   `json:"headline"`
	Positions      []string `json:"positions"`
	FieldsOfStudy  []string `json:"fields_of_study"`
	Skills         []string `json:"skills"`
	PreferredTypes []string `json:"preferred_employment_types"`
	Industries     []string `json:"preferred_industries"`
}

type jobMatchJob struct {
	JobID       string   `json:"job_id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Skills      []string `json:"skills"`
}

type jobMatchInput struct {
	Profile jobMatchProfile `json:"profile"`
	Jobs    []jobMatchJob   `json:"jobs"`
}

type jobMatchAnswer struct {
	Matches []struct {
		JobID     string `json:"job_id"`
		Relevance int    `json:"relevance"`
	} `json:"matches"`
}

func clip(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// JobMatchPrompt builds the semantic assist prompt for candidate jobs
// (FR-607). names resolves the jobs' skill ids; unknown ids are left out.
// The answer is numeric, so the prompt carries no language and one cached
// answer serves every UI language.
func JobMatchPrompt(p Profile, jobs []Job, names map[uuid.UUID]string) (domain.Prompt, error) {
	in := jobMatchInput{Jobs: make([]jobMatchJob, len(jobs))}
	in.Profile = jobMatchProfile{
		Headline: clip(p.Headline, 200), Positions: []string{}, FieldsOfStudy: []string{}, Skills: []string{},
		PreferredTypes: nonNil(p.Preferences.EmploymentTypes), Industries: nonNil(p.Preferences.Industries),
	}
	for _, e := range p.Experiences {
		in.Profile.Positions = append(in.Profile.Positions, clip(e.Position, 100))
	}
	for _, e := range p.Educations {
		in.Profile.FieldsOfStudy = append(in.Profile.FieldsOfStudy, clip(e.FieldOfStudy, 100))
	}
	for _, s := range p.Skills {
		in.Profile.Skills = append(in.Profile.Skills, s.Name)
	}
	for i, j := range jobs {
		mj := jobMatchJob{JobID: j.ID.String(), Title: clip(j.Title, 150), Description: clip(j.Description, semanticDescLen), Skills: []string{}}
		for _, id := range slices.Concat(j.RequiredSkills, j.NiceSkills) {
			if n, ok := names[id]; ok {
				mj.Skills = append(mj.Skills, n)
			}
		}
		in.Jobs[i] = mj
	}
	b, err := json.Marshal(in)
	if err != nil {
		return domain.Prompt{}, err
	}
	return domain.Prompt{Name: domain.PromptJobMatch, Schema: jobMatchSchema, System: jobMatchSystem, User: string(b)}, nil
}

// parseRelevance reads the answer, keeping one relevance (0–100) per known
// job.
func parseRelevance(raw json.RawMessage, jobs []Job) (map[uuid.UUID]int, error) {
	var ans jobMatchAnswer
	if err := json.Unmarshal(raw, &ans); err != nil {
		return nil, err
	}
	known := make(map[uuid.UUID]bool, len(jobs))
	for _, j := range jobs {
		known[j.ID] = true
	}
	out := map[uuid.UUID]int{}
	for _, m := range ans.Matches {
		id, err := uuid.Parse(m.JobID)
		if err != nil || !known[id] {
			continue
		}
		if _, dup := out[id]; !dup {
			out[id] = min(100, max(0, m.Relevance))
		}
	}
	return out, nil
}
