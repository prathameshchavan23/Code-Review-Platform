package notification

import (
	"context"
	"database/sql"
	"log"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Service struct {
	db *sql.DB
	UnimplementedNotificationServiceServer
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

func (s *Service) CreateNotification(userID, notifType, message, reviewID string) error {
	id := uuid.New().String()
	_, err := s.db.Exec(
		"INSERT INTO notifications (id, user_id, type, message, review_id) VALUES (?, ?, ?, ?, ?)",
		id, userID, notifType, message, reviewID,
	)
	if err != nil {
		log.Printf("Failed to create notification: %v", err)
	}
	return err
}

func (s *Service) GetNotifications(ctx context.Context, req *GetNotificationsRequest) (*NotificationsResponse, error) {
	limit := req.Limit
	if limit <= 0 {
		limit = 20
	}

	query := "SELECT id, user_id, type, message, COALESCE(review_id, '') as review_id, is_read, created_at FROM notifications WHERE user_id = ?"
	args := []interface{}{req.UserId}

	if req.UnreadOnly {
		query += " AND is_read = 0"
	}

	query += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, limit, req.Offset)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, status.Error(codes.Internal, "database error")
	}
	defer rows.Close()

	var notifications []*Notification
	for rows.Next() {
		var n Notification
		var isRead int
		if err := rows.Scan(&n.Id, &n.UserId, &n.Type, &n.Message, &n.ReviewId, &isRead, &n.CreatedAt); err != nil {
			continue
		}
		n.IsRead = isRead == 1
		notifications = append(notifications, &n)
	}

	// Get unread count
	var unreadCount int32
	s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM notifications WHERE user_id = ? AND is_read = 0", req.UserId).Scan(&unreadCount)

	return &NotificationsResponse{
		Notifications: notifications,
		UnreadCount:   unreadCount,
	}, nil
}

func (s *Service) MarkAsRead(ctx context.Context, req *MarkReadRequest) (*Empty, error) {
	_, err := s.db.ExecContext(ctx,
		"UPDATE notifications SET is_read = 1 WHERE id = ? AND user_id = ?",
		req.NotificationId, req.UserId,
	)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to mark notification as read")
	}
	return &Empty{}, nil
}
