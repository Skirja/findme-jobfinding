package llm

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// stubJobDescInput is the input of the job_description prompt.
type stubJobDescInput struct {
	Language        string   `json:"language"`
	Title           string   `json:"title"`
	Keywords        []string `json:"keywords"`
	EmploymentType  string   `json:"employment_type"`
	ExperienceLevel string   `json:"experience_level"`
	CompanyName     string   `json:"company_name"`
}

var stubEmploymentTypes = map[string]stubText{
	"internship": {"magang", "internship"},
	"full_time":  {"penuh waktu", "full-time"},
	"part_time":  {"paruh waktu", "part-time"},
	"contract":   {"kontrak", "contract"},
	"freelance":  {"freelance", "freelance"},
}

var stubLevels = map[string]stubText{
	"internship":  {"tingkat magang", "internship level"},
	"entry_level": {"tingkat pemula (entry level)", "entry level"},
}

// stubJobDescription writes a deterministic job description draft from the
// prompt input (ADR-0027 §5): the same input always gives the same draft,
// in the input language, and the description is always longer than the
// 50-character minimum of a job.
func stubJobDescription(user string) (map[string]string, error) {
	var in stubJobDescInput
	if err := json.Unmarshal([]byte(user), &in); err != nil {
		return nil, fmt.Errorf("%w: stub input: %w", domain.ErrLLMFailed, err)
	}
	lang := in.Language
	company := in.CompanyName
	if company == "" {
		company = stubText{"tim kami", "our team"}.in(lang)
	}
	var kind []string
	if t, ok := stubEmploymentTypes[in.EmploymentType]; ok {
		kind = append(kind, t.in(lang))
	}
	if l, ok := stubLevels[in.ExperienceLevel]; ok {
		kind = append(kind, l.in(lang))
	}
	intro := stubText{
		"Kami membuka posisi " + in.Title + " di " + company,
		"We are looking for a " + in.Title + " to join " + company,
	}.in(lang)
	if len(kind) > 0 {
		intro += " (" + strings.Join(kind, ", ") + ")"
	}
	intro += "."
	paras := []string{intro + " " + stubText{
		"Kamu akan bekerja bersama tim untuk merancang, membangun, dan meningkatkan hasil kerja yang berdampak langsung bagi pengguna.",
		"You will work with the team to design, build and improve work that directly helps our users.",
	}.in(lang)}
	if len(in.Keywords) > 0 {
		paras = append(paras, stubText{
			"Sehari-hari kamu akan menggunakan " + strings.Join(in.Keywords, ", ") + ".",
			"Day to day you will work with " + strings.Join(in.Keywords, ", ") + ".",
		}.in(lang))
	}
	duties := []string{
		stubText{"Tanggung jawab:", "Responsibilities:"}.in(lang),
		stubText{"- Mengerjakan tugas " + in.Title + " bersama mentor dan tim", "- Deliver " + in.Title + " tasks with a mentor and the team"}.in(lang),
		stubText{"- Mendokumentasikan pekerjaan dan berbagi kemajuan secara rutin", "- Document your work and share progress regularly"}.in(lang),
		stubText{"- Belajar dan menerapkan praktik terbaik di bidangnya", "- Learn and apply the best practices of the field"}.in(lang),
	}
	paras = append(paras, strings.Join(duties, "\n"))

	reqs := make([]string, 0, len(in.Keywords)+3)
	for _, k := range in.Keywords {
		reqs = append(reqs, stubText{"- Memahami " + k, "- Working knowledge of " + k}.in(lang))
	}
	reqs = append(reqs,
		stubText{"- Komunikasi dan kerja sama tim yang baik", "- Good communication and teamwork"}.in(lang),
		stubText{"- Mau belajar dan menerima masukan", "- Eager to learn and open to feedback"}.in(lang),
		stubText{"- Mampu bekerja dalam Bahasa Indonesia dan bahasa Inggris dasar", "- Able to work in Indonesian and basic English"}.in(lang),
	)
	return map[string]string{
		"description":  strings.Join(paras, "\n\n"),
		"requirements": strings.Join(reqs, "\n"),
	}, nil
}
