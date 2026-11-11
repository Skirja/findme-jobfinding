package mail_test

import (
	"strings"
	"testing"

	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/mail"
)

// TC-AUTH-103, TC-ORG-226: the transactional templates render in id and en,
// keep only the required variables (never the link) and reject bad ones.
func TestTransactionalTemplates(t *testing.T) {
	invite, ok := mail.TransactionalTemplate(mail.TemplateMemberInvite)
	if !ok {
		t.Fatal("member_invite missing")
	}
	vars, err := invite.Variables(map[string]string{"link": "https://x/y?token=1", "organization_name": " Tech "})
	if err != nil || len(vars) != 1 || vars["organization_name"] != "Tech" {
		t.Fatalf("vars = %v, %v", vars, err)
	}
	for _, bad := range []map[string]string{{}, {"organization_name": "a\r\nBcc: x"}, {"organization_name": strings.Repeat("a", 256)}} {
		if _, err := invite.Variables(bad); err == nil {
			t.Fatalf("accepted %v", bad)
		}
	}
	link := "https://findme.test/invitations/accept?token=abc"
	id, err := invite.Render("id", link, vars)
	if err != nil || id.Subject != "Undangan bergabung dengan Tech di FINDME" || !strings.Contains(id.Text, link) || !strings.Contains(id.HTML, link) {
		t.Fatalf("id = %+v, %v", id, err)
	}
	en, _ := invite.Render("en", link, vars)
	if en.Subject != "Join Tech on FINDME" || !strings.Contains(en.Text, "7 days") {
		t.Fatalf("en = %+v", en)
	}
	if other, _ := invite.Render("fr", link, vars); other.Subject != id.Subject {
		t.Fatal("an unknown locale falls back to id")
	}
	for _, name := range []string{mail.TemplateVerifyEmail, mail.TemplateResetPassword} {
		tpl, ok := mail.TransactionalTemplate(name)
		if !ok {
			t.Fatalf("%s missing", name)
		}
		if v, err := tpl.Variables(map[string]string{"link": link}); err != nil || len(v) != 0 {
			t.Fatalf("%s vars = %v, %v", name, v, err)
		}
	}
	if _, ok := mail.TransactionalTemplate("welcome"); ok {
		t.Fatal("event templates are not transactional")
	}
}

// TC-NOTIF-906: event email subjects and the company organization link.
func TestEventSubjectsAndLinks(t *testing.T) {
	if s, err := mail.Subject(mail.TemplateWelcome, nil); err != nil || s != "Selamat datang di FINDME / Welcome to FINDME" {
		t.Fatalf("subject = %q, %v", s, err)
	}
	if _, err := mail.Subject("nope", nil); err == nil {
		t.Fatal("unknown template must fail")
	}
	m, err := mail.Render(mail.TemplateOrganizationVerified, map[string]string{"organization_type": "company"}, "https://findme.test")
	if err != nil || !strings.Contains(m.Text, "https://findme.test/employer/organization") {
		t.Fatalf("verified = %+v, %v", m, err)
	}
}
