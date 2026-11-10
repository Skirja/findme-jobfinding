package httptransport

import (
	"context"
	"math"

	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/notify"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/transport/http/gen"
)

func toNotification(n domain.Notification) gen.Notification {
	data := n.Data
	if data == nil {
		data = map[string]any{}
	}
	return gen.Notification{
		Id: n.ID, Type: gen.NotificationType(n.Type), Title: n.Title, Body: n.Body, Data: data,
		IsRead: n.IsRead, ReadAt: n.ReadAt, CreatedAt: n.CreatedAt,
	}
}

// int32Of clamps n to the int32 range of the contract.
func int32Of(n int64) int32 {
	switch {
	case n > math.MaxInt32:
		return math.MaxInt32
	case n < math.MinInt32:
		return math.MinInt32
	}
	return int32(n)
}

func toPreferences(p domain.Preferences) gen.NotificationPreferences {
	return gen.NotificationPreferences{
		EmailNotifications: p.EmailNotifications, ApplicationStatus: p.ApplicationStatus,
		JobAlerts: p.JobAlerts, Messages: p.Messages, System: p.System,
	}
}

// ListNotifications implements FR-902.
func (s *Server) ListNotifications(ctx context.Context, req gen.ListNotificationsRequestObject) (gen.ListNotificationsResponseObject, error) {
	me, err := caller(ctx)
	if err != nil {
		return nil, err
	}
	q := notify.ListQuery{IsRead: req.Params.IsRead}
	if req.Params.Type != nil {
		t := domain.Type(*req.Params.Type)
		q.Type = &t
	}
	if req.Params.Page != nil {
		q.Page = int(*req.Params.Page)
	}
	if req.Params.PerPage != nil {
		q.PerPage = int(*req.Params.PerPage)
	}
	page, err := s.svc.List(ctx, me, q)
	if err != nil {
		return nil, mapErr(err)
	}
	items := make([]gen.Notification, len(page.Items))
	for i, n := range page.Items {
		items[i] = toNotification(n)
	}
	pages := (page.Total + int64(page.PerPage) - 1) / int64(page.PerPage)
	return gen.ListNotifications200JSONResponse{
		Success: true, Data: items,
		Meta: gen.NotificationListMeta{
			Page: int32Of(int64(page.Page)), PerPage: int32Of(int64(page.PerPage)), Total: page.Total,
			TotalPages: int32Of(pages), UnreadCount: page.Unread,
		},
	}, nil
}

// MarkNotificationRead implements FR-903.
func (s *Server) MarkNotificationRead(ctx context.Context, req gen.MarkNotificationReadRequestObject) (gen.MarkNotificationReadResponseObject, error) {
	me, err := caller(ctx)
	if err != nil {
		return nil, err
	}
	n, err := s.svc.MarkRead(ctx, me, req.NotificationId)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.MarkNotificationRead200JSONResponse{Success: true, Data: toNotification(n)}, nil
}

// MarkAllNotificationsRead implements FR-904.
func (s *Server) MarkAllNotificationsRead(ctx context.Context, _ gen.MarkAllNotificationsReadRequestObject) (gen.MarkAllNotificationsReadResponseObject, error) {
	me, err := caller(ctx)
	if err != nil {
		return nil, err
	}
	n, err := s.svc.MarkAllRead(ctx, me)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.MarkAllNotificationsRead200JSONResponse{Success: true, Data: gen.ReadAllResult{Updated: n}}, nil
}

// DeleteNotification implements FR-905.
func (s *Server) DeleteNotification(ctx context.Context, req gen.DeleteNotificationRequestObject) (gen.DeleteNotificationResponseObject, error) {
	me, err := caller(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.svc.Delete(ctx, me, req.NotificationId); err != nil {
		return nil, mapErr(err)
	}
	return gen.DeleteNotification200JSONResponse{Success: true, Message: "deleted"}, nil
}

// GetNotificationPreferences implements FR-907.
func (s *Server) GetNotificationPreferences(ctx context.Context, _ gen.GetNotificationPreferencesRequestObject) (gen.GetNotificationPreferencesResponseObject, error) {
	me, err := caller(ctx)
	if err != nil {
		return nil, err
	}
	p, err := s.svc.Preferences(ctx, me)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.GetNotificationPreferences200JSONResponse{Success: true, Data: toPreferences(p)}, nil
}

// UpdateNotificationPreferences implements FR-907.
func (s *Server) UpdateNotificationPreferences(ctx context.Context, req gen.UpdateNotificationPreferencesRequestObject) (gen.UpdateNotificationPreferencesResponseObject, error) {
	me, err := caller(ctx)
	if err != nil {
		return nil, err
	}
	b := req.Body
	p, err := s.svc.UpdatePreferences(ctx, me, domain.PreferencesPatch{
		EmailNotifications: b.EmailNotifications, ApplicationStatus: b.ApplicationStatus,
		JobAlerts: b.JobAlerts, Messages: b.Messages, System: b.System,
	})
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.UpdateNotificationPreferences200JSONResponse{Success: true, Data: toPreferences(p)}, nil
}
