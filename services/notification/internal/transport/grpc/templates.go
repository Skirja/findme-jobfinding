package grpctransport

import (
	"bytes"
	htmltemplate "html/template"
	texttemplate "text/template"

	notificationv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/notification/v1"
)

// copyText is the wording of one template in one locale.
type copyText struct {
	Subject, Intro, Action, Expiry, Ignore string
}

// template renders one transactional email in id or en.
type template struct {
	copy map[string]copyText
}

var (
	textBody = texttemplate.Must(texttemplate.New("text").Parse(
		"{{.Intro}}\n\n{{.Link}}\n\n{{.Expiry}}\n{{.Ignore}}\n\nFINDME\n"))
	htmlBody = htmltemplate.Must(htmltemplate.New("html").Parse(`<!doctype html>
<html><body style="font-family:sans-serif;line-height:1.5;color:#111">
<p>{{.Intro}}</p>
<p><a href="{{.Link}}" style="display:inline-block;padding:10px 16px;background:#111;color:#fff;text-decoration:none;border-radius:6px">{{.Action}}</a></p>
<p style="font-size:13px;color:#555">{{.Expiry}}<br>{{.Ignore}}</p>
<p style="font-size:13px;color:#555">{{.Link}}</p>
<p>FINDME</p>
</body></html>
`))
)

var templates = map[notificationv1.Template]template{
	notificationv1.Template_TEMPLATE_VERIFY_EMAIL: {copy: map[string]copyText{
		"id": {
			Subject: "Verifikasi email FINDME kamu",
			Intro:   "Terima kasih sudah mendaftar di FINDME. Klik tautan di bawah untuk memverifikasi email kamu.",
			Action:  "Verifikasi email",
			Expiry:  "Tautan ini berlaku 24 jam dan hanya bisa dipakai sekali.",
			Ignore:  "Kalau kamu tidak mendaftar, abaikan email ini.",
		},
		"en": {
			Subject: "Verify your FINDME email",
			Intro:   "Thanks for signing up for FINDME. Open the link below to verify your email.",
			Action:  "Verify email",
			Expiry:  "This link is valid for 24 hours and works once.",
			Ignore:  "If you did not sign up, ignore this email.",
		},
	}},
	notificationv1.Template_TEMPLATE_RESET_PASSWORD: {copy: map[string]copyText{
		"id": {
			Subject: "Reset kata sandi FINDME",
			Intro:   "Ada permintaan untuk mengatur ulang kata sandi akun FINDME kamu. Klik tautan di bawah untuk membuat kata sandi baru.",
			Action:  "Atur ulang kata sandi",
			Expiry:  "Tautan ini berlaku 30 menit dan hanya bisa dipakai sekali. Semua perangkat akan keluar setelah kata sandi diganti.",
			Ignore:  "Kalau kamu tidak memintanya, abaikan email ini; kata sandi kamu tidak berubah.",
		},
		"en": {
			Subject: "Reset your FINDME password",
			Intro:   "Someone asked to reset the password of your FINDME account. Open the link below to choose a new password.",
			Action:  "Reset password",
			Expiry:  "This link is valid for 30 minutes and works once. Every device is signed out after the change.",
			Ignore:  "If you did not ask for this, ignore this email; your password stays the same.",
		},
	}},
}

func (t template) render(locale, link string) (Message, error) {
	c := t.copy[locale]
	data := struct {
		copyText
		Link string
	}{c, link}
	var txt, html bytes.Buffer
	if err := textBody.Execute(&txt, data); err != nil {
		return Message{}, err
	}
	if err := htmlBody.Execute(&html, data); err != nil {
		return Message{}, err
	}
	return Message{Subject: c.Subject, Text: txt.String(), HTML: html.String()}, nil
}
