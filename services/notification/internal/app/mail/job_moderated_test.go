package mail_test

import (
	"strings"
	"testing"

	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/mail"
)

// TC-ADMIN-713: the job moderation email is bilingual, names the job, the
// decision and the reason, and opens the notification list (the event
// does not say whether the owner is an employer or a campus).
func TestTC_ADMIN_713_RenderJobModeratedEmail(t *testing.T) {
	m, err := mail.Render(mail.TemplateJobModerated, map[string]string{
		"job_title": "Frontend Intern", "status_id": "dihapus", "status_en": "removed", "reason": "<i>Lowongan palsu</i>",
	}, "https://findme.test")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(m.Subject, "Frontend Intern") || !strings.Contains(m.Subject, " / ") ||
		!strings.Contains(m.Text, "dihapus") || !strings.Contains(m.Text, "removed") ||
		!strings.Contains(m.Text, "<i>Lowongan palsu</i>") || strings.Contains(m.HTML, "<i>Lowongan") ||
		!strings.Contains(m.Text, "https://findme.test/notifications") || strings.Contains(m.Text, "{") {
		t.Fatalf("rendered = %+v", m)
	}
}
