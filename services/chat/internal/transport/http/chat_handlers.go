package httptransport

import (
	"context"
	"math"
	"net/http"

	"github.com/oapi-codegen/nullable"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/httpx"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/app/chat"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/transport/http/gen"
)

func toInt32(n int) int32 {
	switch {
	case n < 0:
		return 0
	case n > math.MaxInt32:
		return math.MaxInt32
	}
	return int32(n)
}

func null[T any](v *T) nullable.Nullable[T] {
	if v == nil {
		return nullable.NewNullNullable[T]()
	}
	return nullable.NewNullableWithValue(*v)
}

func toParticipant(p chat.ParticipantView) gen.Participant {
	return gen.Participant{Id: p.ID, FullName: null(p.FullName), AvatarUrl: null(p.AvatarURL), Presence: gen.PresenceStatus(p.Presence)}
}

func toConversation(v chat.ConversationView) gen.Conversation {
	emp := gen.EmployerParticipant{
		Id: v.Employer.ID, FullName: null(v.Employer.FullName), AvatarUrl: null(v.Employer.AvatarURL),
		Presence: gen.PresenceStatus(v.Employer.Presence), Organization: nullable.NewNullNullable[gen.ConversationOrganization](),
	}
	if o := v.Employer.Organization; o != nil {
		emp.Organization = nullable.NewNullableWithValue(gen.ConversationOrganization{Id: o.ID, Name: null(o.Name), LogoUrl: null(o.LogoURL)})
	}
	out := gen.Conversation{
		Id: v.ID, Seeker: toParticipant(v.Seeker), Employer: emp, UnreadCount: toInt32(v.Unread),
		Status: gen.ConversationStatus(v.Status), LastMessageAt: null(v.LastAt), CreatedAt: v.CreatedAt,
		Job: nullable.NewNullNullable[gen.ConversationJob](), LastMessage: nullable.NewNullNullable[gen.LastMessage](),
	}
	if j := v.Job; j != nil {
		out.Job = nullable.NewNullableWithValue(gen.ConversationJob{Id: j.ID, Title: null(j.Title), Slug: null(j.Slug)})
	}
	if m := v.Last; m != nil {
		out.LastMessage = nullable.NewNullableWithValue(gen.LastMessage{
			Id: m.ID, Content: m.Content, Type: gen.MessageType(m.Type), SenderId: m.SenderID, SentAt: m.SentAt,
		})
	}
	return out
}

func toMessage(m chat.MessageView) gen.Message {
	out := gen.Message{
		Id: m.ID, ConversationId: m.ConversationID, SenderId: m.SenderID, Content: m.Content,
		Type: gen.MessageType(m.Type), ReadAt: null(m.ReadAt), SentAt: m.SentAt,
		Attachment: nullable.NewNullNullable[gen.Attachment](),
	}
	if a := m.Attachment; a != nil {
		out.Attachment = nullable.NewNullableWithValue(gen.Attachment{
			FileName: a.FileName, FileSize: a.FileSize, ContentType: a.ContentType, Url: null(m.AttachmentURL),
		})
	}
	return out
}

func cursorMeta(next *string, limit int) gen.CursorMeta {
	return gen.CursorMeta{NextCursor: null(next), HasMore: next != nil, Limit: toInt32(limit)}
}

// CreateWsTicket implements FR-415.
func (s *Server) CreateWsTicket(ctx context.Context, _ gen.CreateWsTicketRequestObject) (gen.CreateWsTicketResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	t, err := s.svc.IssueTicket(ctx, a, originOf(ctx))
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.CreateWsTicket200JSONResponse{Success: true, Data: gen.WsTicket{Ticket: t, ExpiresIn: toInt32(s.svc.TicketTTL())}}, nil
}

// ConnectChatWebSocket answers the twin route /api/v1/ws: the WebSocket is
// served only on the absolute /ws path, by the gateway.
func (s *Server) ConnectChatWebSocket(context.Context, gen.ConnectChatWebSocketRequestObject) (gen.ConnectChatWebSocketResponseObject, error) {
	return nil, httpx.NewError(http.StatusNotFound, httpx.CodeNotFound, "resource not found")
}

// ListConversations implements FR-402.
func (s *Server) ListConversations(ctx context.Context, req gen.ListConversationsRequestObject) (gen.ListConversationsResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	in := chat.ListInput{}
	if req.Params.Status != nil {
		in.Status = string(*req.Params.Status)
	}
	if req.Params.Cursor != nil {
		in.Cursor = *req.Params.Cursor
	}
	if req.Params.Limit != nil {
		in.Limit = int(*req.Params.Limit)
	}
	page, err := s.svc.ListConversations(ctx, a, in)
	if err != nil {
		return nil, mapErr(err)
	}
	items := make([]gen.Conversation, len(page.Items))
	for i, c := range page.Items {
		items[i] = toConversation(c)
	}
	return gen.ListConversations200JSONResponse{Success: true, Data: items, Meta: cursorMeta(page.Next, page.Limit)}, nil
}

// CreateConversation implements FR-403.
func (s *Server) CreateConversation(ctx context.Context, req gen.CreateConversationRequestObject) (gen.CreateConversationResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	v, created, err := s.svc.CreateConversation(ctx, a, chat.CreateInput{
		RecipientID: req.Body.RecipientId, JobID: req.Body.JobId, InitialMessage: req.Body.InitialMessage,
	})
	if err != nil {
		return nil, mapErr(err)
	}
	if created {
		return gen.CreateConversation201JSONResponse{Success: true, Data: toConversation(v)}, nil
	}
	return gen.CreateConversation200JSONResponse{Success: true, Data: toConversation(v)}, nil
}

// GetConversation implements FR-402 for one conversation.
func (s *Server) GetConversation(ctx context.Context, req gen.GetConversationRequestObject) (gen.GetConversationResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	v, err := s.svc.GetConversation(ctx, a, req.ConversationId)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.GetConversation200JSONResponse{Success: true, Data: toConversation(v)}, nil
}

// ArchiveConversation implements FR-411.
func (s *Server) ArchiveConversation(ctx context.Context, req gen.ArchiveConversationRequestObject) (gen.ArchiveConversationResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	v, err := s.svc.Archive(ctx, a, req.ConversationId)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.ArchiveConversation200JSONResponse{Success: true, Data: toConversation(v)}, nil
}

// BlockConversation implements FR-412.
func (s *Server) BlockConversation(ctx context.Context, req gen.BlockConversationRequestObject) (gen.BlockConversationResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	v, err := s.svc.Block(ctx, a, req.ConversationId)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.BlockConversation200JSONResponse{Success: true, Data: toConversation(v)}, nil
}

// CreateAttachmentUpload implements the attachment presign of FR-404.
func (s *Server) CreateAttachmentUpload(ctx context.Context, req gen.CreateAttachmentUploadRequestObject) (gen.CreateAttachmentUploadResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	up, err := s.svc.CreateAttachmentUpload(ctx, a, req.ConversationId, chat.UploadInput{
		ContentType: req.Body.ContentType, Length: req.Body.ContentLength, FileName: req.Body.FileName,
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.CreateAttachmentUpload201JSONResponse{Success: true, Data: gen.AttachmentUpload{
		ObjectKey: up.ObjectKey, Url: up.URL, Method: gen.AttachmentUploadMethod(up.Method), Headers: up.Headers, ExpiresAt: up.Expires,
	}}, nil
}

// ListMessages implements FR-406.
func (s *Server) ListMessages(ctx context.Context, req gen.ListMessagesRequestObject) (gen.ListMessagesResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	var cursor string
	if req.Params.Cursor != nil {
		cursor = *req.Params.Cursor
	}
	limit := 0
	if req.Params.Limit != nil {
		limit = int(*req.Params.Limit)
	}
	page, err := s.svc.ListMessages(ctx, a, req.ConversationId, cursor, limit)
	if err != nil {
		return nil, mapErr(err)
	}
	items := make([]gen.Message, len(page.Items))
	for i, m := range page.Items {
		items[i] = toMessage(m)
	}
	return gen.ListMessages200JSONResponse{Success: true, Data: items, Meta: cursorMeta(page.Next, page.Limit)}, nil
}

// SendMessage implements FR-405 (the REST fallback of FR-404).
func (s *Server) SendMessage(ctx context.Context, req gen.SendMessageRequestObject) (gen.SendMessageResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	m, err := s.svc.SendMessage(ctx, a, req.ConversationId, chat.SendInput{
		Type: string(req.Body.Type), Content: req.Body.Content, AttachmentKey: req.Body.AttachmentKey,
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.SendMessage201JSONResponse{Success: true, Data: toMessage(m)}, nil
}

// MarkConversationRead implements FR-407 and FR-408.
func (s *Server) MarkConversationRead(ctx context.Context, req gen.MarkConversationReadRequestObject) (gen.MarkConversationReadResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	r, err := s.svc.MarkRead(ctx, a, req.ConversationId, markReadTarget(req.Body))
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.MarkConversationRead200JSONResponse{Success: true, Data: gen.ReadResult{Updated: toInt32(r.Updated), ReadAt: r.ReadAt}}, nil
}

// markReadTarget is the optional message_id of the body.
func markReadTarget(b *gen.MarkConversationReadJSONRequestBody) *openapi_types.UUID {
	if b == nil {
		return nil
	}
	return b.MessageId
}

// GetPresence implements FR-409.
func (s *Server) GetPresence(ctx context.Context, req gen.GetPresenceRequestObject) (gen.GetPresenceResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	p, err := s.svc.Presence(ctx, a, req.UserId)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.GetPresence200JSONResponse{Success: true, Data: gen.Presence{
		UserId: p.UserID, Status: gen.PresenceStatus(p.Status), LastSeen: null(p.LastSeen),
	}}, nil
}
