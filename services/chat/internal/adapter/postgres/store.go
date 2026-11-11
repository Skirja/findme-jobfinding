package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/pgtx"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/adapter/postgres/sqlc"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/app/chat"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/domain"
)

// Store implements chat.Store over the chat schema.
type Store struct {
	repo
	tx pgtx.Runner
}

var _ chat.Store = (*Store)(nil)

// NewStore builds a Store over pool.
func NewStore(pool *pgxpool.Pool) *Store {
	w := outbox.NewWriter("chat", NewEventStore(pool))
	return &Store{repo: repo{q: sqlc.New(pool), outbox: w}, tx: pgtx.Pool{DB: pool}}
}

// InTx implements chat.Store.
func (s *Store) InTx(ctx context.Context, fn func(ctx context.Context, tx chat.Tx) error) error {
	return s.tx.InTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, s.Bind(tx))
	})
}

// Bind runs the use cases inside tx, the transaction of an event consumer.
func (s *Store) Bind(tx pgx.Tx) chat.Tx {
	return &repo{q: sqlc.New(tx), outbox: s.outbox, tx: tx}
}

// repo implements chat.Tx over a pool or a transaction. tx is nil outside
// a transaction; events need one.
type repo struct {
	q      *sqlc.Queries
	outbox *outbox.Writer
	tx     pgx.Tx
}

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}

// toInt32 clamps a page size to int32.
func toInt32(n int) int32 {
	switch {
	case n < 0:
		return 0
	case n > math.MaxInt32:
		return math.MaxInt32
	}
	return int32(n)
}

func nullUUID(id *uuid.UUID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: *id, Valid: true}
}

func fromNull(u pgtype.UUID) *uuid.UUID {
	if !u.Valid {
		return nil
	}
	id := uuid.UUID(u.Bytes)
	return &id
}

func conversation(c sqlc.Conversation) domain.Conversation {
	return domain.Conversation{
		ID: c.ID, SeekerID: c.SeekerID, EmployerID: c.EmployerID,
		OrganizationID: fromNull(c.OrganizationID), JobID: fromNull(c.JobID),
		Status: c.Status, LastMessageAt: c.LastMessageAt, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
	}
}

func message(m sqlc.Message) (domain.Message, error) {
	out := domain.Message{
		ID: m.ID, ConversationID: m.ConversationID, SenderID: m.SenderID, Content: m.Content,
		Type: m.Type, ReadAt: m.ReadAt, SentAt: m.SentAt,
	}
	if len(m.Metadata) > 0 && m.Type == domain.TypeFile {
		var a domain.Attachment
		if err := json.Unmarshal(m.Metadata, &a); err != nil {
			return domain.Message{}, fmt.Errorf("chat: message %s metadata: %w", m.ID, err)
		}
		out.Attachment = &a
	}
	return out, nil
}

func messages(rows []sqlc.Message) ([]domain.Message, error) {
	out := make([]domain.Message, 0, len(rows))
	for _, r := range rows {
		m, err := message(r)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}

// FindConversation implements chat.Tx.
func (r *repo) FindConversation(ctx context.Context, seeker, employer uuid.UUID, job *uuid.UUID) (domain.Conversation, error) {
	c, err := r.q.FindConversation(ctx, sqlc.FindConversationParams{SeekerID: seeker, EmployerID: employer, JobID: nullUUID(job)})
	if err != nil {
		return domain.Conversation{}, notFound(err)
	}
	return conversation(c), nil
}

// InsertConversation implements chat.Tx.
func (r *repo) InsertConversation(ctx context.Context, c domain.Conversation) (domain.Conversation, bool, error) {
	row, err := r.q.InsertConversation(ctx, sqlc.InsertConversationParams{
		SeekerID: c.SeekerID, EmployerID: c.EmployerID, OrganizationID: nullUUID(c.OrganizationID),
		JobID: nullUUID(c.JobID), Now: c.CreatedAt,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		existing, err := r.FindConversation(ctx, c.SeekerID, c.EmployerID, c.JobID)
		return existing, false, err
	}
	if err != nil {
		return domain.Conversation{}, false, err
	}
	return conversation(row), true, nil
}

// GetConversation implements chat.Tx.
func (r *repo) GetConversation(ctx context.Context, id uuid.UUID) (domain.Conversation, error) {
	c, err := r.q.GetConversation(ctx, id)
	if err != nil {
		return domain.Conversation{}, notFound(err)
	}
	return conversation(c), nil
}

// LockConversation implements chat.Tx.
func (r *repo) LockConversation(ctx context.Context, id uuid.UUID) (domain.Conversation, error) {
	c, err := r.q.LockConversation(ctx, id)
	if err != nil {
		return domain.Conversation{}, notFound(err)
	}
	return conversation(c), nil
}

// SetStatus implements chat.Tx.
func (r *repo) SetStatus(ctx context.Context, id uuid.UUID, status string, now time.Time) (domain.Conversation, error) {
	c, err := r.q.SetConversationStatus(ctx, sqlc.SetConversationStatusParams{Status: status, Now: now, ID: id})
	if err != nil {
		return domain.Conversation{}, notFound(err)
	}
	return conversation(c), nil
}

// InsertMessage implements chat.Tx.
func (r *repo) InsertMessage(ctx context.Context, m domain.Message) (domain.Message, error) {
	var meta []byte
	if m.Attachment != nil {
		b, err := json.Marshal(m.Attachment)
		if err != nil {
			return domain.Message{}, err
		}
		meta = b
	}
	row, err := r.q.InsertMessage(ctx, sqlc.InsertMessageParams{
		ConversationID: m.ConversationID, SenderID: m.SenderID, Content: m.Content, Type: m.Type,
		Metadata: meta, SentAt: m.SentAt,
	})
	if err != nil {
		return domain.Message{}, err
	}
	if err := r.q.TouchConversation(ctx, sqlc.TouchConversationParams{At: m.SentAt, ID: m.ConversationID}); err != nil {
		return domain.Message{}, err
	}
	return message(row)
}

// GetMessage implements chat.Tx.
func (r *repo) GetMessage(ctx context.Context, conversationID, id uuid.UUID) (domain.Message, error) {
	m, err := r.q.GetMessage(ctx, sqlc.GetMessageParams{ConversationID: conversationID, ID: id})
	if err != nil {
		return domain.Message{}, notFound(err)
	}
	return message(m)
}

func lastMessage(id uuid.UUID, content, typ string, sender uuid.UUID, at time.Time) *domain.LastMessage {
	if id == uuid.Nil {
		return nil
	}
	return &domain.LastMessage{ID: id, Content: content, Type: typ, SenderID: sender, SentAt: at}
}

// ListConversations implements chat.Tx.
func (r *repo) ListConversations(ctx context.Context, user uuid.UUID, status string, after *chat.Cursor, limit int) ([]chat.ConversationRow, error) {
	p := sqlc.ListConversationsParams{UserID: user, Status: status, Lim: toInt32(limit)}
	if after != nil {
		p.AfterAt, p.AfterID = &after.At, nullUUID(&after.ID)
	}
	rows, err := r.q.ListConversations(ctx, p)
	if err != nil {
		return nil, err
	}
	out := make([]chat.ConversationRow, len(rows))
	for i, x := range rows {
		out[i] = chat.ConversationRow{
			Conversation: conversation(sqlc.Conversation{
				ID: x.ID, SeekerID: x.SeekerID, EmployerID: x.EmployerID, OrganizationID: x.OrganizationID,
				JobID: x.JobID, Status: x.Status, LastMessageAt: x.LastMessageAt, CreatedAt: x.CreatedAt, UpdatedAt: x.UpdatedAt,
			}),
			Last:   lastMessage(x.LastID, x.LastContent, x.LastType, x.LastSenderID, x.LastSentAt),
			Unread: int(x.UnreadCount),
		}
	}
	return out, nil
}

// GetConversationRow implements chat.Tx.
func (r *repo) GetConversationRow(ctx context.Context, user, id uuid.UUID) (chat.ConversationRow, error) {
	x, err := r.q.GetConversationRow(ctx, sqlc.GetConversationRowParams{UserID: user, ID: id})
	if err != nil {
		return chat.ConversationRow{}, notFound(err)
	}
	return chat.ConversationRow{
		Conversation: conversation(sqlc.Conversation{
			ID: x.ID, SeekerID: x.SeekerID, EmployerID: x.EmployerID, OrganizationID: x.OrganizationID,
			JobID: x.JobID, Status: x.Status, LastMessageAt: x.LastMessageAt, CreatedAt: x.CreatedAt, UpdatedAt: x.UpdatedAt,
		}),
		Last:   lastMessage(x.LastID, x.LastContent, x.LastType, x.LastSenderID, x.LastSentAt),
		Unread: int(x.UnreadCount),
	}, nil
}

// ListMessages implements chat.Tx.
func (r *repo) ListMessages(ctx context.Context, conversationID uuid.UUID, before *chat.Cursor, limit int) ([]domain.Message, error) {
	p := sqlc.ListMessagesParams{ConversationID: conversationID, Lim: toInt32(limit)}
	if before != nil {
		p.BeforeAt, p.BeforeID = &before.At, nullUUID(&before.ID)
	}
	rows, err := r.q.ListMessages(ctx, p)
	if err != nil {
		return nil, err
	}
	return messages(rows)
}

// MarkRead implements chat.Tx.
func (r *repo) MarkRead(ctx context.Context, conversationID, reader uuid.UUID, upTo *chat.Cursor, now time.Time) (int, *domain.Message, error) {
	p := sqlc.MarkReadParams{Now: &now, ConversationID: conversationID, ReaderID: reader}
	if upTo != nil {
		p.UpToAt, p.UpToID = &upTo.At, nullUUID(&upTo.ID)
	}
	rows, err := r.q.MarkRead(ctx, p)
	if err != nil || len(rows) == 0 {
		return 0, nil, err
	}
	newest := rows[0]
	for _, m := range rows[1:] {
		if m.SentAt.After(newest.SentAt) || m.SentAt.Equal(newest.SentAt) && m.ID.String() > newest.ID.String() {
			newest = m
		}
	}
	m, err := message(newest)
	if err != nil {
		return 0, nil, err
	}
	return len(rows), &m, nil
}

// SharesConversation implements chat.Tx.
func (r *repo) SharesConversation(ctx context.Context, a, b uuid.UUID) (bool, error) {
	return r.q.SharesConversation(ctx, sqlc.SharesConversationParams{A: a, B: b})
}

// PartnerIDs implements chat.Tx.
func (r *repo) PartnerIDs(ctx context.Context, user uuid.UUID) ([]uuid.UUID, error) {
	return r.q.PartnerIDs(ctx, user)
}

// UnreadDue implements chat.Tx: the due messages grouped by conversation
// and recipient, the newest of each group named.
func (r *repo) UnreadDue(ctx context.Context, sentBefore, sentAfter time.Time, limit int) ([]chat.UnreadBatch, error) {
	rows, err := r.q.UnreadDue(ctx, sqlc.UnreadDueParams{SentBefore: sentBefore, SentAfter: sentAfter, Lim: toInt32(limit)})
	if err != nil {
		return nil, err
	}
	type key struct{ conv, recipient uuid.UUID }
	idx := map[key]int{}
	var out []chat.UnreadBatch
	for _, m := range rows {
		k := key{m.ConversationID, m.RecipientID}
		i, ok := idx[k]
		if !ok {
			idx[k] = len(out)
			out = append(out, chat.UnreadBatch{ConversationID: m.ConversationID, RecipientID: m.RecipientID})
			i = len(out) - 1
		}
		b := &out[i]
		b.MessageID, b.SenderID, b.SentAt = m.ID, m.SenderID, m.SentAt
		b.MessageIDs = append(b.MessageIDs, m.ID)
	}
	return out, nil
}

// MarkNotified implements chat.Tx.
func (r *repo) MarkNotified(ctx context.Context, ids []uuid.UUID, now time.Time) error {
	return r.q.MarkNotified(ctx, sqlc.MarkNotifiedParams{Now: &now, Ids: ids})
}

// UpsertPresence implements chat.Tx.
func (r *repo) UpsertPresence(ctx context.Context, p domain.Presence, now time.Time) error {
	return r.q.UpsertPresence(ctx, sqlc.UpsertPresenceParams{UserID: p.UserID, Status: p.Status, LastSeen: p.LastSeen, Now: now})
}

// GetPresence implements chat.Tx.
func (r *repo) GetPresence(ctx context.Context, user uuid.UUID) (domain.Presence, error) {
	p, err := r.q.GetPresence(ctx, user)
	if err != nil {
		return domain.Presence{}, notFound(err)
	}
	return domain.Presence{UserID: p.UserID, Status: p.Status, LastSeen: p.LastSeen}, nil
}

// DeleteUser implements chat.Tx.
func (r *repo) DeleteUser(ctx context.Context, user uuid.UUID) ([]string, error) {
	keys, err := r.q.UserAttachmentKeys(ctx, user)
	if err != nil {
		return nil, err
	}
	if err := r.q.DeleteUserConversations(ctx, user); err != nil {
		return nil, err
	}
	return keys, r.q.DeleteUserPresence(ctx, user)
}

// AddEvent implements chat.Tx.
func (r *repo) AddEvent(ctx context.Context, e outbox.Event) error {
	if r.tx == nil {
		return errors.New("chat: events need a transaction")
	}
	_, err := r.outbox.Add(ctx, r.tx, e)
	return err
}
