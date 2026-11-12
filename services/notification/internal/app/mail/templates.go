package mail

import (
	"bytes"
	"errors"
	htmltemplate "html/template"
	"strings"
	texttemplate "text/template"
)

// Event email templates (FR-906). Event emails are bilingual (Indonesian,
// then English): events carry no language and the service stores none.
const (
	TemplateWelcome              = "welcome"
	TemplateOrganizationVerified = "organization_verified"
	TemplateOrganizationRejected = "organization_rejected"
	TemplatePaymentCompleted     = "payment_completed"
	TemplateSubscriptionExpiring = "subscription_expiring"
	TemplateSubscriptionExpired  = "subscription_expired"
	TemplateApplicationStatus    = "application_status"
	TemplateJobAlert             = "job_alert"
	TemplateMessageUnread        = "message_unread"
	TemplateJobModerated         = "job_moderated"
)

// copyText is the wording of one template in one language. Lines may hold
// {placeholders} filled from the template data; the HTML body escapes them.
type copyText struct {
	Subject string
	Lines   []string
	Action  string
}

type eventTemplate struct {
	id, en copyText
	// path is the web path the action button opens.
	path func(data map[string]string) string
}

var eventTemplates = map[string]eventTemplate{
	TemplateWelcome: {
		id: copyText{
			Subject: "Selamat datang di FINDME",
			Lines:   []string{"Halo {name},", "Akun FINDME kamu sudah siap. Lengkapi profil kamu supaya lebih mudah ditemukan untuk magang dan pekerjaan pertama."},
			Action:  "Buka FINDME",
		},
		en: copyText{
			Subject: "Welcome to FINDME",
			Lines:   []string{"Hi {name},", "Your FINDME account is ready. Complete your profile so internships and first jobs can find you."},
			Action:  "Open FINDME",
		},
		path: func(map[string]string) string { return "/login" },
	},
	TemplateOrganizationVerified: {
		id: copyText{
			Subject: "Organisasi kamu sudah terverifikasi",
			Lines:   []string{"Kabar baik! Organisasi kamu sudah diverifikasi oleh tim FINDME dan kini menampilkan lencana terverifikasi."},
			Action:  "Lihat organisasi",
		},
		en: copyText{
			Subject: "Your organization is verified",
			Lines:   []string{"Good news! The FINDME team verified your organization, and it now shows the verified badge."},
			Action:  "View organization",
		},
		path: organizationPath,
	},
	TemplateOrganizationRejected: {
		id: copyText{
			Subject: "Verifikasi organisasi ditolak",
			Lines:   []string{"Tim FINDME belum dapat memverifikasi organisasi kamu.", "Alasan: {reason}", "Perbarui data organisasi lalu ajukan verifikasi lagi."},
			Action:  "Perbarui organisasi",
		},
		en: copyText{
			Subject: "Organization verification declined",
			Lines:   []string{"The FINDME team could not verify your organization.", "Reason: {reason}", "Update the organization details and request verification again."},
			Action:  "Update organization",
		},
		path: organizationPath,
	},
	TemplatePaymentCompleted: {
		id: copyText{
			Subject: "Pembayaran berhasil",
			Lines:   []string{"Pembayaran invoice {invoice_number} sebesar {amount} sudah kami terima.", "{item_id}"},
			Action:  "Lihat tagihan",
		},
		en: copyText{
			Subject: "Payment received",
			Lines:   []string{"We received the payment of {amount} for invoice {invoice_number}.", "{item_en}"},
			Action:  "View billing",
		},
		path: billingPath,
	},
	TemplateSubscriptionExpiring: {
		id: copyText{
			Subject: "Langganan kamu segera berakhir",
			Lines:   []string{"Paket {plan_name} organisasi kamu berlaku sampai {end_date}.", "Perpanjang paling lambat tanggal itu supaya lowongan unggulan dan fitur premium tetap aktif."},
			Action:  "Perpanjang langganan",
		},
		en: copyText{
			Subject: "Your subscription ends soon",
			Lines:   []string{"Your organization's {plan_name} plan is valid until {end_date}.", "Renew by then to keep featured listings and premium features active."},
			Action:  "Renew subscription",
		},
		path: billingPath,
	},
	TemplateSubscriptionExpired: {
		id: copyText{
			Subject: "Langganan kamu sudah berakhir",
			Lines:   []string{"Paket {plan_name} organisasi kamu sudah berakhir. Lowongan unggulan, talent pool, dan analitik lanjutan kini nonaktif.", "Pilih paket baru untuk mengaktifkannya lagi."},
			Action:  "Pilih paket",
		},
		en: copyText{
			Subject: "Your subscription has ended",
			Lines:   []string{"Your organization's {plan_name} plan has ended. Featured listings, the talent pool and advanced analytics are now off.", "Choose a new plan to turn them back on."},
			Action:  "Choose a plan",
		},
		path: billingPath,
	},
	TemplateApplicationStatus: {
		id: copyText{
			Subject: "Status lamaran kamu diperbarui",
			Lines:   []string{"Lamaran kamu untuk {job_title} di {organization_name} sekarang berstatus: {status_id}."},
			Action:  "Lihat lamaran",
		},
		en: copyText{
			Subject: "Your application status changed",
			Lines:   []string{"Your application for {job_title} at {organization_name} is now: {status_en}."},
			Action:  "View application",
		},
		path: func(data map[string]string) string { return "/seeker/applications/" + data["application_id"] },
	},
	TemplateJobAlert: {
		id: copyText{
			Subject: "Lowongan baru untuk pencarian kamu: {headline_id}",
			Lines:   []string{"Lowongan baru yang cocok dengan pencarian tersimpan \"{saved_search_name}\" ({count}):", "{job_list}"},
			Action:  "Lihat lowongan",
		},
		en: copyText{
			Subject: "New jobs for your saved search: {headline_en}",
			Lines:   []string{"New jobs match your saved search \"{saved_search_name}\" ({count}):", "{job_list}"},
			Action:  "View on FINDME",
		},
		path: jobAlertPath,
	},
	TemplateMessageUnread: {
		id: copyText{
			Subject: "Kamu punya pesan yang belum dibaca",
			Lines:   []string{"{sender_name} mengirim pesan yang belum kamu baca selama lebih dari satu jam.", "Ada pesan di FINDME yang belum kamu baca selama lebih dari satu jam."},
			Action:  "Buka percakapan",
		},
		en: copyText{
			Subject: "You have an unread message",
			Lines:   []string{"{sender_name} sent you a message that has been unread for over an hour.", "A message on FINDME has been unread for over an hour."},
			Action:  "Open the conversation",
		},
		path: func(data map[string]string) string { return "/messages/" + data["conversation_id"] },
	},
	// The moderation event does not say whether the owner is an employer or
	// a campus, so the link opens the notification list of either.
	TemplateJobModerated: {
		id: copyText{
			Subject: "Lowongan {job_title} {status_id} oleh admin",
			Lines:   []string{"Tim FINDME meninjau lowongan {job_title} dan statusnya sekarang: {status_id}.", "Alasan: {reason}", "Perbarui lowongan sesuai alasan di atas atau hubungi tim FINDME bila ada pertanyaan."},
			Action:  "Lihat notifikasi",
		},
		en: copyText{
			Subject: "Your job {job_title} was {status_en} by an admin",
			Lines:   []string{"The FINDME team reviewed your job {job_title}, and it is now: {status_en}.", "Reason: {reason}", "Update the job to address the reason above, or contact the FINDME team with any questions."},
			Action:  "View notifications",
		},
		path: func(map[string]string) string { return "/notifications" },
	},
}

func billingPath(map[string]string) string { return "/employer/billing" }

// jobAlertPath opens the job of a one-job alert, else the saved searches.
func jobAlertPath(data map[string]string) string {
	if slug := data["job_slug"]; slug != "" {
		return "/jobs/" + slug
	}
	return "/seeker/saved/searches"
}

func organizationPath(data map[string]string) string {
	if data["organization_type"] == "campus" {
		return "/campus/organization"
	}
	return "/employer/organization"
}

// Subject is the subject line of template name, its {placeholders}
// filled from data (a missing value is "-").
func Subject(name string, data map[string]string) (string, error) {
	t, ok := eventTemplates[name]
	if !ok {
		return "", errUnknown
	}
	return fill(t.id.Subject, data) + " / " + fill(t.en.Subject, data), nil
}

var errUnknown = errors.New("mail: unknown template")

type section struct {
	Lines  []string
	Action string
}

type body struct {
	ID, EN section
	Link   string
}

var (
	textBody = texttemplate.Must(texttemplate.New("text").Parse(
		"{{range .ID.Lines}}{{.}}\n{{end}}\n{{.ID.Action}}: {{.Link}}\n\n---\n\n" +
			"{{range .EN.Lines}}{{.}}\n{{end}}\n{{.EN.Action}}: {{.Link}}\n\nFINDME\n"))
	htmlBody = htmltemplate.Must(htmltemplate.New("html").Parse(`<!doctype html>
<html><body style="font-family:sans-serif;line-height:1.5;color:#111">
{{range .ID.Lines}}<p>{{.}}</p>
{{end}}<p><a href="{{.Link}}" style="display:inline-block;padding:10px 16px;background:#111;color:#fff;text-decoration:none;border-radius:6px">{{.ID.Action}}</a></p>
<hr style="border:none;border-top:1px solid #ddd;margin:24px 0">
<div lang="en">
{{range .EN.Lines}}<p>{{.}}</p>
{{end}}<p><a href="{{.Link}}">{{.EN.Action}}</a></p>
</div>
<p style="font-size:13px;color:#555">{{.Link}}</p>
<p>FINDME</p>
</body></html>
`))
)

// Render renders template name with data; links point at origin. A missing
// placeholder value renders as "-".
func Render(name string, data map[string]string, origin string) (Message, error) {
	t, ok := eventTemplates[name]
	if !ok {
		return Message{}, errUnknown
	}
	subject, _ := Subject(name, data)
	b := body{
		ID:   section{Lines: fillAll(t.id.Lines, data), Action: t.id.Action},
		EN:   section{Lines: fillAll(t.en.Lines, data), Action: t.en.Action},
		Link: strings.TrimRight(origin, "/") + t.path(data),
	}
	var txt, html bytes.Buffer
	if err := textBody.Execute(&txt, b); err != nil {
		return Message{}, err
	}
	if err := htmlBody.Execute(&html, b); err != nil {
		return Message{}, err
	}
	return Message{Subject: subject, Text: txt.String(), HTML: html.String()}, nil
}

// fillAll fills the lines and drops a line that has a placeholder without
// a value ("Halo {name}," for an account without a name).
func fillAll(lines []string, data map[string]string) []string {
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		if s, ok := fillLine(l, data); ok {
			out = append(out, s)
		}
	}
	return out
}

// fill replaces each {name} placeholder with its value, or "-".
func fill(s string, data map[string]string) string {
	out, _ := fillLine(s, data)
	return out
}

// fillLine replaces each {name} placeholder of the template text with its
// value; ok is false when a value is missing (it is then "-"). Values are
// never scanned for placeholders.
func fillLine(s string, data map[string]string) (string, bool) {
	var b strings.Builder
	ok := true
	for {
		start := strings.IndexByte(s, '{')
		end := strings.IndexByte(s, '}')
		if start < 0 || end < start {
			b.WriteString(s)
			return b.String(), ok
		}
		v := strings.TrimSpace(data[s[start+1:end]])
		if v == "" {
			v, ok = "-", false
		}
		b.WriteString(s[:start])
		b.WriteString(v)
		s = s[end+1:]
	}
}
