package mail_test

import (
	"strings"
	"testing"

	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/mail"
)

// AGENTS.md: a provider error is logged without the full recipient address.
func TestMaskAddresses(t *testing.T) {
	got := mail.MaskAddresses("smtp: rcpt: 550 5.1.1 <budi@example.com>: Recipient budi.s@mail.co.id rejected")
	if strings.Contains(got, "budi@example.com") || strings.Contains(got, "budi.s@mail.co.id") ||
		!strings.Contains(got, "b***@example.com") || !strings.Contains(got, "550 5.1.1") {
		t.Fatalf("masked = %q", got)
	}
	if mail.MaskAddresses("brevo: status 503") != "brevo: status 503" {
		t.Fatal("text without an address is unchanged")
	}
}

// TC-NOTIF-906: event emails are bilingual, escape their data and link to
// the web origin.
func TestRenderEventEmail(t *testing.T) {
	m, err := mail.Render(mail.TemplateOrganizationRejected, map[string]string{"organization_type": "campus", "reason": "<b>NIM</b> {name}"}, "https://findme.test/")
	if err != nil {
		t.Fatal(err)
	}
	if m.Subject != "Verifikasi organisasi ditolak / Organization verification declined" ||
		!strings.Contains(m.HTML, "&lt;b&gt;NIM&lt;/b&gt; {name}") || strings.Contains(m.HTML, "<b>NIM") ||
		!strings.Contains(m.Text, "https://findme.test/campus/organization") || !strings.Contains(m.Text, "Reason: <b>NIM</b> {name}") {
		t.Fatalf("rendered = %+v", m)
	}
	// A placeholder without a value drops its line: no "Halo -," for an
	// account without a name.
	w, err := mail.Render(mail.TemplateWelcome, map[string]string{"name": " "}, "https://findme.test")
	if err != nil || strings.Contains(w.Text, "Halo") || strings.Contains(w.Text, "Hi ") ||
		!strings.Contains(w.Text, "Akun FINDME kamu sudah siap") {
		t.Fatalf("welcome without a name = %q, %v", w.Text, err)
	}
	if w, _ = mail.Render(mail.TemplateWelcome, map[string]string{"name": "Budi"}, "https://findme.test"); !strings.Contains(w.Text, "Halo Budi,") {
		t.Fatalf("welcome = %q", w.Text)
	}
	if _, err := mail.Render("nope", nil, "https://findme.test"); err == nil {
		t.Fatal("unknown template must fail")
	}
}

// TC-PAY-516, TC-PAY-515, TC-PAY-514: the billing emails are bilingual and
// open the billing dashboard.
func TestRenderBillingEmails(t *testing.T) {
	for tpl, data := range map[string]map[string]string{
		mail.TemplatePaymentCompleted:     {"invoice_number": "INV-2026-000001", "amount": "Rp 999.000", "item_id": "Paket Pro aktif.", "item_en": "Pro is active."},
		mail.TemplateSubscriptionExpiring: {"plan_name": "Pro", "end_date": "17-11-2026"},
		mail.TemplateSubscriptionExpired:  {"plan_name": "Pro"},
	} {
		m, err := mail.Render(tpl, data, "https://findme.test")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(m.Text, "https://findme.test/employer/billing") || !strings.Contains(m.Subject, " / ") || strings.Contains(m.Text, "{") {
			t.Fatalf("%s = %q / %q", tpl, m.Subject, m.Text)
		}
	}
}

// TC-JOB-338: the application status email names the job, the
// organization and the status in both languages and opens the application.
func TestTC_JOB_338_RenderApplicationStatus(t *testing.T) {
	m, err := mail.Render(mail.TemplateApplicationStatus, map[string]string{
		"job_title": "Frontend Intern", "organization_name": "Tech Startup", "status_id": "masuk daftar pendek",
		"status_en": "shortlisted", "application_id": "0192a3b4-0000-7000-8000-000000000001",
	}, "https://findme.test")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Frontend Intern", "Tech Startup", "masuk daftar pendek", "shortlisted",
		"https://findme.test/seeker/applications/0192a3b4-0000-7000-8000-000000000001"} {
		if !strings.Contains(m.Text, want) || !strings.Contains(m.HTML, want) {
			t.Fatalf("missing %q in %q", want, m.Text)
		}
	}
	if !strings.Contains(m.Subject, " / ") {
		t.Fatalf("subject = %q", m.Subject)
	}
}
