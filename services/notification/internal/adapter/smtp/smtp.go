// Package smtp delivers emails over plain SMTP. In dev it talks to Mailpit
// (FINDME_NOTIFICATION_SMTP_HOST/PORT); production uses the Brevo adapter
// behind the same mail.Sender port.
package smtp

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	appmail "github.com/Skirja/findme-jobfinding/services/notification/internal/app/mail"
)

// Sender implements mail.Sender.
type Sender struct {
	Host string
	Port int
}

// Send writes m as a multipart/alternative (text and HTML) message and
// returns its Message-ID.
func (s Sender) Send(ctx context.Context, m appmail.Message) (string, error) {
	from, err := mail.ParseAddress(m.From)
	if err != nil {
		return "", fmt.Errorf("%w: smtp: from address", appmail.ErrPermanent)
	}
	id := messageID(from.Address)
	body, err := build(m, id)
	if err != nil {
		return "", err
	}
	return id, s.deliver(ctx, from.Address, m.To, body)
}

func (s Sender) deliver(ctx context.Context, from, to string, body []byte) error {
	d := net.Dialer{Timeout: 5 * time.Second}
	conn, err := d.DialContext(ctx, "tcp", net.JoinHostPort(s.Host, strconv.Itoa(s.Port)))
	if err != nil {
		return fmt.Errorf("smtp: dial: %w", err)
	}
	if dl, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(dl)
	}
	c, err := smtp.NewClient(conn, s.Host)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("smtp: hello: %w", err)
	}
	defer func() { _ = c.Close() }()
	if err := c.Mail(from); err != nil {
		return fmt.Errorf("smtp: mail from: %w", err)
	}
	if err := c.Rcpt(to); err != nil {
		return fmt.Errorf("smtp: rcpt: %w", err)
	}
	w, err := c.Data()
	if err != nil {
		return fmt.Errorf("smtp: data: %w", err)
	}
	if _, err := w.Write(body); err != nil {
		return fmt.Errorf("smtp: write: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("smtp: end data: %w", err)
	}
	// The server accepted the message (250 after DATA). A failing QUIT does
	// not undo that, and reporting it would release the idempotency key and
	// let a retry send the email twice.
	_ = c.Quit()
	return nil
}

// messageID is a unique Message-ID in the sender's domain.
func messageID(from string) string {
	domain := "findme.local"
	if at := strings.LastIndexByte(from, '@'); at >= 0 {
		domain = from[at+1:]
	}
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return "<" + hex.EncodeToString(b) + "@" + domain + ">"
}

func build(m appmail.Message, id string) ([]byte, error) {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	boundary := "findme-" + hex.EncodeToString(b)
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMessage-ID: %s\r\nMIME-Version: 1.0\r\n",
		m.From, m.To, mime.QEncoding.Encode("utf-8", m.Subject), time.Now().UTC().Format(time.RFC1123Z), id)
	fmt.Fprintf(&buf, "Content-Type: multipart/alternative; boundary=%q\r\n\r\n", boundary)
	for _, part := range []struct{ ctype, body string }{{"text/plain", m.Text}, {"text/html", m.HTML}} {
		fmt.Fprintf(&buf, "--%s\r\nContent-Type: %s; charset=utf-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n", boundary, part.ctype)
		qp := quotedprintable.NewWriter(&buf)
		if _, err := qp.Write([]byte(part.body)); err != nil {
			return nil, err
		}
		if err := qp.Close(); err != nil {
			return nil, err
		}
		buf.WriteString("\r\n")
	}
	fmt.Fprintf(&buf, "--%s--\r\n", boundary)
	return buf.Bytes(), nil
}
