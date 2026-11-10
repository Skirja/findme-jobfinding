package smtp_test

import (
	"bufio"
	"net"
	"strings"
	"testing"

	"github.com/Skirja/findme-jobfinding/services/notification/internal/adapter/smtp"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/mail"
)

// fakeSMTP accepts one message and returns its DATA.
func fakeSMTP(t *testing.T, dropOnQuit bool) (port int, data <-chan string) {
	t.Helper()
	var lc net.ListenConfig
	lis, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lis.Close() })
	out := make(chan string, 1)
	go func() {
		conn, err := lis.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		r := bufio.NewReader(conn)
		w := func(s string) { _, _ = conn.Write([]byte(s + "\r\n")) }
		w("220 fake")
		var body strings.Builder
		inData := false
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			if inData {
				if line == ".\r\n" {
					inData = false
					out <- body.String()
					w("250 ok")
					continue
				}
				body.WriteString(line)
				continue
			}
			switch cmd := strings.ToUpper(strings.TrimSpace(line)); {
			case strings.HasPrefix(cmd, "EHLO"), strings.HasPrefix(cmd, "HELO"):
				w("250 fake")
			case cmd == "DATA":
				inData = true
				w("354 go")
			case cmd == "QUIT":
				if !dropOnQuit {
					w("221 bye")
				}
				return
			default:
				w("250 ok")
			}
		}
	}()
	return lis.Addr().(*net.TCPAddr).Port, out
}

func TestSend(t *testing.T) {
	port, data := fakeSMTP(t, false)
	id, err := smtp.Sender{Host: "127.0.0.1", Port: port}.Send(t.Context(), mail.Message{
		From: "FINDME <no-reply@findme.test>", To: "budi@example.com", Subject: "Verifikasi email",
		Text: "Klik https://findme.test/verify-email?token=abc", HTML: `<a href="https://findme.test/verify-email?token=abc">x</a>`,
	})
	if err != nil {
		t.Fatal(err)
	}
	got := <-data
	if !strings.HasSuffix(id, "@findme.test>") || !strings.Contains(got, "Message-ID: "+id) {
		t.Fatalf("message id %q missing from:\n%s", id, got)
	}
	for _, want := range []string{"To: budi@example.com", "multipart/alternative", "text/plain", "text/html", "token=3Dabc"} {
		if !strings.Contains(got, want) {
			t.Fatalf("message lacks %q:\n%s", want, got)
		}
	}
}

// Once the server accepted the message, a connection dropped at QUIT is not a
// delivery failure (a retry would send the email twice).
func TestSendIgnoresQuitFailure(t *testing.T) {
	port, data := fakeSMTP(t, true)
	_, err := smtp.Sender{Host: "127.0.0.1", Port: port}.Send(t.Context(), mail.Message{
		From: "FINDME <no-reply@findme.test>", To: "budi@example.com", Subject: "x", Text: "t", HTML: "h",
	})
	if err != nil {
		t.Fatalf("accepted message reported as failed: %v", err)
	}
	if got := <-data; !strings.Contains(got, "To: budi@example.com") {
		t.Fatalf("data = %q", got)
	}
}
