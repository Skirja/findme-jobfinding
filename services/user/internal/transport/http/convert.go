package httptransport

import (
	"github.com/oapi-codegen/nullable"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/Skirja/findme-jobfinding/services/user/internal/app/profile"
	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/user/internal/transport/http/gen"
)

// Every nullable response field is set explicitly: an unspecified
// nullable.Nullable would not marshal as null.

func toSocialLinks(l domain.SocialLinks) gen.SocialLinks {
	return gen.SocialLinks{Github: nstr(l.GitHub), Linkedin: nstr(l.LinkedIn), Twitter: nstr(l.Twitter), Website: nstr(l.Website)}
}

func fromSocialLinks(l gen.SocialLinks) domain.SocialLinks {
	return domain.SocialLinks{GitHub: optStr(l.Github), LinkedIn: optStr(l.Linkedin), Twitter: optStr(l.Twitter), Website: optStr(l.Website)}
}

func nbool(p *bool) nullable.Nullable[bool] {
	if p == nil {
		return nullable.NewNullNullable[bool]()
	}
	return nullable.NewNullableWithValue(*p)
}

func nint64(p *int64) nullable.Nullable[int64] {
	if p == nil {
		return nullable.NewNullNullable[int64]()
	}
	return nullable.NewNullableWithValue(*p)
}

func optOf[T any](v nullable.Nullable[T]) *T {
	if !v.IsSpecified() || v.IsNull() {
		return nil
	}
	x := v.MustGet()
	return &x
}

func toPreferences(p domain.Preferences) gen.Preferences {
	et := make([]gen.PreferencesEmploymentType, len(p.EmploymentType))
	for i, v := range p.EmploymentType {
		et[i] = gen.PreferencesEmploymentType(v)
	}
	el := make([]gen.PreferencesExperienceLevel, len(p.ExperienceLevel))
	for i, v := range p.ExperienceLevel {
		el[i] = gen.PreferencesExperienceLevel(v)
	}
	ind := append([]string{}, p.Industries...)
	return gen.Preferences{
		EmploymentType: &et, ExperienceLevel: &el, Industries: &ind,
		Remote: nbool(p.Remote), SalaryMin: nint64(p.SalaryMin), SalaryMax: nint64(p.SalaryMax),
		TalentPool: &p.TalentPool,
	}
}

func fromPreferences(p gen.Preferences) domain.Preferences {
	var out domain.Preferences
	if p.EmploymentType != nil {
		for _, v := range *p.EmploymentType {
			out.EmploymentType = append(out.EmploymentType, string(v))
		}
	}
	if p.ExperienceLevel != nil {
		for _, v := range *p.ExperienceLevel {
			out.ExperienceLevel = append(out.ExperienceLevel, string(v))
		}
	}
	if p.Industries != nil {
		out.Industries = append(out.Industries, *p.Industries...)
	}
	out.Remote, out.SalaryMin, out.SalaryMax = optOf(p.Remote), optOf(p.SalaryMin), optOf(p.SalaryMax)
	out.TalentPool = p.TalentPool != nil && *p.TalentPool
	return out
}

func toProfile(v profile.View) gen.Profile {
	return gen.Profile{
		Id: v.ID, UserId: v.UserID, FullName: v.FullName, Phone: nstr(v.Phone), Bio: nstr(v.Bio),
		LocationCity: nstr(v.LocationCity), LocationProvince: nstr(v.LocationProvince), AvatarUrl: nstr(v.AvatarURL),
		Headline: nstr(v.Headline), Language: gen.UiLanguage(v.Language), ProfileCompleteness: domain.Int32(v.Completeness),
		SocialLinks: toSocialLinks(v.SocialLinks), Preferences: toPreferences(v.Preferences),
		VerifiedCampuses: toVerifiedCampuses(v.VerifiedCampuses), CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt,
		ProfileCompletenessItems: toCompletenessItems(v.CompletenessItems),
	}
}

func toCompletenessItems(items []domain.CompletenessItem) []gen.ProfileCompletenessItem {
	out := make([]gen.ProfileCompletenessItem, len(items))
	for i, it := range items {
		out[i] = gen.ProfileCompletenessItem{Key: gen.ProfileCompletenessItemKey(it.Key), Weight: domain.Int32(it.Weight), Completed: it.Completed}
	}
	return out
}

func toEducation(e domain.Education) gen.Education {
	return gen.Education{
		Id: e.ID, Institution: e.Institution, Degree: gen.Degree(e.Degree), FieldOfStudy: nstr(e.FieldOfStudy),
		Gpa: nstr(e.GPA), StartDate: openapi_types.Date{Time: e.StartDate}, EndDate: ndate(e.EndDate),
		IsCurrent: e.IsCurrent, Description: nstr(e.Description),
	}
}

func toExperience(e domain.Experience) gen.Experience {
	ach := append([]string{}, e.Achievements...)
	return gen.Experience{
		Id: e.ID, CompanyName: e.CompanyName, Position: e.Position, EmploymentType: gen.EmploymentType(e.EmploymentType),
		StartDate: openapi_types.Date{Time: e.StartDate}, EndDate: ndate(e.EndDate), IsCurrent: e.IsCurrent,
		Description: nstr(e.Description), Achievements: ach,
	}
}

func toPortfolio(p domain.Portfolio) gen.Portfolio {
	return gen.Portfolio{Id: p.ID, Title: p.Title, Url: p.URL, Type: gen.PortfolioType(p.Type), Description: nstr(p.Description)}
}

func toUserSkill(s domain.UserSkill) gen.UserSkill {
	return gen.UserSkill{
		Id: s.ID, SkillId: s.SkillID, Name: s.Name, Category: gen.SkillCategory(s.Category), Level: gen.SkillLevel(s.Level),
		Verified: s.Verified, VerifiedAt: ntime(s.VerifiedAt),
	}
}

func toParsed(p *domain.ParsedResume) nullable.Nullable[gen.ParsedResume] {
	if p == nil {
		return nullable.NewNullNullable[gen.ParsedResume]()
	}
	out := gen.ParsedResume{Name: nstr(p.Name), Email: nstr(p.Email), Skills: append([]string{}, p.Skills...)}
	out.Experience = make([]struct {
		CompanyName string                                `json:"company_name"`
		EndDate     nullable.Nullable[openapi_types.Date] `json:"end_date"`
		Position    string                                `json:"position"`
		StartDate   nullable.Nullable[openapi_types.Date] `json:"start_date"`
	}, len(p.Experience))
	for i, e := range p.Experience {
		out.Experience[i].CompanyName, out.Experience[i].Position = e.CompanyName, e.Position
		out.Experience[i].StartDate, out.Experience[i].EndDate = ndate(e.StartDate), ndate(e.EndDate)
	}
	out.Education = make([]struct {
		Degree      nullable.Nullable[string]             `json:"degree"`
		EndDate     nullable.Nullable[openapi_types.Date] `json:"end_date"`
		Institution string                                `json:"institution"`
		StartDate   nullable.Nullable[openapi_types.Date] `json:"start_date"`
	}, len(p.Education))
	for i, e := range p.Education {
		out.Education[i].Institution, out.Education[i].Degree = e.Institution, nstr(e.Degree)
		out.Education[i].StartDate, out.Education[i].EndDate = ndate(e.StartDate), ndate(e.EndDate)
	}
	return nullable.NewNullableWithValue(out)
}

func toResume(r profile.ResumeView) gen.Resume {
	return gen.Resume{
		Id: r.ID, FileUrl: r.URL, FileName: r.FileName, FileType: gen.ResumeFileType(r.FileType), FileSizeKb: domain.Int32(r.FileSizeKB),
		ParseStatus: gen.ParseStatus(r.ParseStatus), ParseError: nstr(r.ParseErrorCode), ParsedData: toParsed(r.ParsedData),
		IsPrimary: r.IsPrimary, UploadedAt: r.UploadedAt,
	}
}

func toVideo(v profile.VideoView) gen.VideoCv {
	return gen.VideoCv{
		Id: v.ID, VideoUrl: v.URL, ThumbnailUrl: nullable.NewNullNullable[string](), DurationSeconds: domain.Int32(v.DurationSeconds),
		FileType: gen.VideoCvFileType(v.FileType), UploadedAt: v.UploadedAt,
	}
}

func toTicket(t profile.UploadTicket) gen.UploadTicketEnvelope {
	return gen.UploadTicketEnvelope{Success: true, Data: gen.UploadTicket{
		ObjectKey: t.ObjectKey, Url: t.URL, Method: gen.UploadTicketMethod(t.Method), Headers: t.Headers, ExpiresAt: t.Expires,
	}}
}

func mapSlice[T, U any](in []T, f func(T) U) []U {
	out := make([]U, len(in))
	for i, v := range in {
		out[i] = f(v)
	}
	return out
}
