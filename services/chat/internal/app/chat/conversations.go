package chat

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/chat/internal/domain"
)

// CreateInput starts a conversation (FR-403).
type CreateInput struct {
	RecipientID    uuid.UUID
	JobID          *uuid.UUID
	InitialMessage *string
}

// CreateConversation starts (or returns) the conversation between the
// caller and a user of the other role, optionally about a job of the
// employer's organization (ADR-0023 §1–§3). created is false when it
// already existed.
func (s *Service) CreateConversation(ctx context.Context, a Actor, in CreateInput) (ConversationView, bool, error) {
	if err := allowRole(a); err != nil {
		return ConversationView{}, false, err
	}
	var content string
	if in.InitialMessage != nil {
		c, code := domain.NormalizeContent(*in.InitialMessage)
		if code != "" {
			return ConversationView{}, false, domain.Invalid("initial_message", code)
		}
		content = c
	}
	if in.RecipientID == a.UserID {
		return ConversationView{}, false, domain.Invalid("recipient_id", "invalid_recipient")
	}
	users, err := s.d.Directory.Users(ctx, []uuid.UUID{in.RecipientID})
	if err != nil {
		return ConversationView{}, false, domain.ErrUnavailable
	}
	r, ok := users[in.RecipientID]
	want := domain.RoleEmployer
	if a.Role == domain.RoleEmployer {
		want = domain.RoleSeeker
	}
	if !ok || r.Role != want {
		return ConversationView{}, false, domain.Invalid("recipient_id", "invalid_recipient")
	}
	seeker, employer := a.UserID, in.RecipientID
	if a.Role == domain.RoleEmployer {
		seeker, employer = in.RecipientID, a.UserID
	}
	org, err := s.d.Directory.MemberOrganization(ctx, employer)
	if err == nil && org.Type != "company" {
		err = domain.ErrNotFound
	}
	switch {
	case errors.Is(err, domain.ErrNotFound) && a.Role == domain.RoleEmployer:
		return ConversationView{}, false, domain.ErrOrganizationNotFound
	case errors.Is(err, domain.ErrNotFound):
		return ConversationView{}, false, domain.Invalid("recipient_id", "invalid_recipient")
	case err != nil:
		return ConversationView{}, false, domain.ErrUnavailable
	}
	if in.JobID != nil {
		jobs, err := s.d.Directory.Jobs(ctx, []uuid.UUID{*in.JobID})
		if err != nil {
			return ConversationView{}, false, domain.ErrUnavailable
		}
		if j, ok := jobs[*in.JobID]; !ok || j.OrganizationID != org.ID {
			return ConversationView{}, false, domain.Invalid("job_id", "not_found")
		}
	}
	if content != "" {
		if err := s.allowSend(ctx, a); err != nil {
			return ConversationView{}, false, err
		}
	}
	now := s.now()
	var (
		conv    domain.Conversation
		created bool
		sent    *domain.Message
	)
	err = s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		c, isNew, err := tx.InsertConversation(ctx, domain.Conversation{
			SeekerID: seeker, EmployerID: employer, OrganizationID: &org.ID, JobID: in.JobID, CreatedAt: now,
		})
		if err != nil {
			return err
		}
		conv, created = c, isNew
		if content == "" {
			return nil
		}
		if c, err = tx.LockConversation(ctx, c.ID); err != nil {
			return err
		}
		if c.Status == domain.StatusBlocked {
			return domain.ErrBlocked
		}
		m, err := tx.InsertMessage(ctx, domain.Message{
			ConversationID: c.ID, SenderID: a.UserID, Content: content, Type: domain.TypeText, SentAt: now,
		})
		sent = &m
		return err
	})
	if err != nil {
		return ConversationView{}, false, err
	}
	if sent != nil {
		s.publishMessage(ctx, conv, *sent, a.UserID, "")
	}
	v, err := s.GetConversation(ctx, a, conv.ID)
	return v, created, err
}

// ListInput filters the conversation list (FR-402).
type ListInput struct {
	Status string
	Cursor string
	Limit  int
}

// ListConversations lists the caller's conversations, newest activity
// first, cursor-based (ADR-0023 §6).
func (s *Service) ListConversations(ctx context.Context, a Actor, in ListInput) (ConversationPage, error) {
	if err := allowRole(a); err != nil {
		return ConversationPage{}, err
	}
	status := in.Status
	if status == "" {
		status = domain.StatusActive
	}
	after, err := decodeCursor(in.Cursor)
	if err != nil {
		return ConversationPage{}, err
	}
	limit := clampLimit(in.Limit, 20)
	rows, err := s.d.Store.ListConversations(ctx, a.UserID, status, after, limit+1)
	if err != nil {
		return ConversationPage{}, err
	}
	page := ConversationPage{Limit: limit}
	if len(rows) > limit {
		rows = rows[:limit]
		last := rows[limit-1]
		at := last.CreatedAt
		if last.LastMessageAt != nil {
			at = *last.LastMessageAt
		}
		next := encodeCursor(Cursor{At: at, ID: last.ID})
		page.Next = &next
	}
	page.Items = s.views(ctx, rows)
	return page, nil
}

// GetConversation returns one conversation of the caller.
func (s *Service) GetConversation(ctx context.Context, a Actor, id uuid.UUID) (ConversationView, error) {
	if err := allowRole(a); err != nil {
		return ConversationView{}, err
	}
	row, err := s.d.Store.GetConversationRow(ctx, a.UserID, id)
	if err != nil {
		return ConversationView{}, err
	}
	return s.views(ctx, []ConversationRow{row})[0], nil
}

// Archive archives the conversation for both participants until the next
// message (FR-411); a blocked one is domain.ErrBlocked.
func (s *Service) Archive(ctx context.Context, a Actor, id uuid.UUID) (ConversationView, error) {
	return s.setStatus(ctx, a, id, domain.StatusArchived)
}

// Block blocks the conversation for good (FR-412).
func (s *Service) Block(ctx context.Context, a Actor, id uuid.UUID) (ConversationView, error) {
	return s.setStatus(ctx, a, id, domain.StatusBlocked)
}

func (s *Service) setStatus(ctx context.Context, a Actor, id uuid.UUID, status string) (ConversationView, error) {
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		if _, err := s.participant(ctx, tx, a, id); err != nil {
			return err
		}
		c, err := tx.LockConversation(ctx, id)
		if err != nil {
			return err
		}
		switch {
		case c.Status == status:
			return nil
		case c.Status == domain.StatusBlocked:
			return domain.ErrBlocked
		}
		_, err = tx.SetStatus(ctx, id, status, s.now())
		return err
	})
	if err != nil {
		return ConversationView{}, err
	}
	return s.GetConversation(ctx, a, id)
}
