package notify

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/mail"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/domain"
)

// Email delivery policy (NFR-403: external calls are retried 3 times).
const (
	// MaxEmailAttempts is the first attempt plus three retries.
	MaxEmailAttempts = 4
	// EmailLease hides a claimed email from other workers while it is sent.
	EmailLease = 2 * time.Minute
	// EmailSendTimeout is the default bound of one provider call; it stays
	// well below EmailLease so a slow send never overlaps a re-claim of the
	// same row.
	EmailSendTimeout = 30 * time.Second
	// EmailBatch is how many emails one pass claims.
	EmailBatch = 20
	// maxErrorLen bounds the stored provider error.
	maxErrorLen = 1000
	// markTimeout bounds the status write after a send. It runs detached
	// from the worker context: a shutdown right after a provider accepted
	// the email must still mark it sent, or it would be sent again.
	markTimeout = 5 * time.Second
)

// EmailBackoff is the delay before retry n (1-based) after a failed
// attempt n.
var EmailBackoff = []time.Duration{30 * time.Second, 2 * time.Minute, 10 * time.Minute}

// errAttemptsExhausted marks a row claimed again after its last attempt
// was interrupted (a crash or timeout outlived the lease).
var errAttemptsExhausted = errors.New("delivery attempts exhausted")

// DeliverDueEmails sends one batch of due queued emails and returns how
// many it claimed. A failure is logged in the row and retried with
// backoff; a permanent failure, or the last attempt, marks it failed. A
// store error on one email does not stop the rest of the batch.
func (s *Service) DeliverDueEmails(ctx context.Context) (int, error) {
	now := s.now()
	batch, err := s.store.ClaimDueEmails(ctx, now, now.Add(EmailLease), EmailBatch)
	if err != nil {
		return 0, err
	}
	var errs []error
	for _, e := range batch {
		if err := s.deliver(ctx, e); err != nil {
			errs = append(errs, err)
		}
	}
	return len(batch), errors.Join(errs...)
}

func (s *Service) deliver(ctx context.Context, e domain.EmailLog) error {
	if e.Attempts > MaxEmailAttempts {
		return s.fail(ctx, e, errAttemptsExhausted)
	}
	m, err := mail.Render(e.Template, e.Data, s.cfg.WebOrigin)
	if err != nil {
		return s.fail(ctx, e, errors.Join(mail.ErrPermanent, err))
	}
	m.From, m.To = s.cfg.From, e.Recipient
	sendCtx, cancel := context.WithTimeout(ctx, s.cfg.SendTimeout)
	id, err := s.mailer.Send(sendCtx, m)
	cancel()
	mctx, mcancel := context.WithTimeout(context.WithoutCancel(ctx), markTimeout)
	defer mcancel()
	if err != nil && ctx.Err() != nil {
		// Interrupted by a shutdown, not refused by the provider: hand the
		// email back without spending the attempt.
		return s.store.ReleaseEmail(mctx, e.ID, s.now())
	}
	if err != nil {
		return s.fail(mctx, e, err)
	}
	var pid *string
	if id != "" {
		pid = &id
	}
	s.logger.InfoContext(ctx, "email sent", "log_id", e.ID.String(), "template", e.Template, "attempt", e.Attempts)
	return s.store.MarkEmailSent(mctx, e.ID, pid, s.now())
}

// fail records a failed attempt: retried with backoff, or final when it is
// permanent or the last one. The stored error keeps the provider's words;
// the log line masks any address in them (AGENTS.md: no full emails in
// logs).
func (s *Service) fail(ctx context.Context, e domain.EmailLog, err error) error {
	msg := truncate(err.Error())
	s.logger.WarnContext(ctx, "email delivery failed", "log_id", e.ID.String(), "template", e.Template,
		"attempt", e.Attempts, "error", mail.MaskAddresses(msg))
	if errors.Is(err, mail.ErrPermanent) || e.Attempts >= MaxEmailAttempts {
		return s.store.MarkEmailFailed(ctx, e.ID, msg)
	}
	return s.store.MarkEmailRetry(ctx, e.ID, msg, s.now().Add(EmailBackoff[min(e.Attempts, len(EmailBackoff))-1]))
}

// truncate makes s valid UTF-8 (Postgres rejects anything else in text)
// and cuts it to at most maxErrorLen bytes on a rune boundary.
func truncate(s string) string {
	s = strings.ToValidUTF8(s, "?")
	if len(s) <= maxErrorLen {
		return s
	}
	cut := maxErrorLen
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut]
}

// RunEmailWorker delivers the queue every interval until ctx ends. A pass
// that fills a whole batch runs again at once.
func RunEmailWorker(ctx context.Context, s *Service, interval time.Duration) error {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		n, err := s.DeliverDueEmails(ctx)
		if err != nil && ctx.Err() == nil {
			s.logger.ErrorContext(ctx, "email worker", "error", err.Error())
		}
		if n == EmailBatch && err == nil {
			continue
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}

// RunRetention purges expired rows every interval until ctx ends.
func RunRetention(ctx context.Context, s *Service, interval time.Duration) error {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		if err := s.PurgeExpired(ctx); err != nil && ctx.Err() == nil {
			s.logger.ErrorContext(ctx, "retention purge", "error", err.Error())
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}
