package review

import (
	"context"
	"database/sql"
	"log"

	"codereview/internal/rabbitmq"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Service struct {
	db *sql.DB
	mq *rabbitmq.RabbitMQ
	UnimplementedReviewServiceServer
}

func NewService(db *sql.DB, mq *rabbitmq.RabbitMQ) *Service {
	return &Service{db: db, mq: mq}
}

func (s *Service) CreateReview(ctx context.Context, req *CreateReviewRequest) (*Review, error) {
	if req.Title == "" || req.CodeContent == "" || req.Language == "" {
		return nil, status.Error(codes.InvalidArgument, "title, code_content, and language are required")
	}

	reviewID := uuid.New().String()
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO reviews (id, title, description, code_content, language, author_id) VALUES (?, ?, ?, ?, ?, ?)",
		reviewID, req.Title, req.Description, req.CodeContent, req.Language, req.AuthorId,
	)
	if err != nil {
		log.Printf("CreateReview error: %v", err)
		return nil, status.Error(codes.Internal, "failed to create review")
	}

	// Publish event to RabbitMQ for analysis
	event := rabbitmq.ReviewEvent{
		ReviewID:    reviewID,
		AuthorID:    req.AuthorId,
		Title:       req.Title,
		CodeContent: req.CodeContent,
		Language:    req.Language,
	}
	if err := s.mq.Publish(rabbitmq.QueueReviewCreated, event); err != nil {
		log.Printf("Failed to publish review.created event: %v", err)
	}

	// Fetch author name
	var authorName string
	s.db.QueryRowContext(ctx, "SELECT username FROM users WHERE id = ?", req.AuthorId).Scan(&authorName)

	return &Review{
		Id:          reviewID,
		Title:       req.Title,
		Description: req.Description,
		CodeContent: req.CodeContent,
		Language:    req.Language,
		Status:      "pending",
		AuthorId:    req.AuthorId,
		AuthorName:  authorName,
	}, nil
}

func (s *Service) GetReview(ctx context.Context, req *GetReviewRequest) (*Review, error) {
	if req.ReviewId == "" {
		return nil, status.Error(codes.InvalidArgument, "review_id is required")
	}

	var r Review
	var desc sql.NullString
	err := s.db.QueryRowContext(ctx,
		`SELECT r.id, r.title, r.description, r.code_content, r.language, r.status,
				r.author_id, u.username, r.created_at, r.updated_at,
				(SELECT COUNT(*) FROM comments WHERE review_id = r.id) as comment_count
		 FROM reviews r JOIN users u ON r.author_id = u.id WHERE r.id = ?`,
		req.ReviewId,
	).Scan(&r.Id, &r.Title, &desc, &r.CodeContent, &r.Language, &r.Status,
		&r.AuthorId, &r.AuthorName, &r.CreatedAt, &r.UpdatedAt, &r.CommentCount)

	if err == sql.ErrNoRows {
		return nil, status.Error(codes.NotFound, "review not found")
	}
	if err != nil {
		log.Printf("GetReview error: %v", err)
		return nil, status.Error(codes.Internal, "database error")
	}
	if desc.Valid {
		r.Description = desc.String
	}
	return &r, nil
}

func (s *Service) ListReviews(ctx context.Context, req *ListReviewsRequest) (*ListReviewsResponse, error) {
	limit := req.Limit
	if limit <= 0 {
		limit = 20
	}

	query := `SELECT r.id, r.title, r.description, r.code_content, r.language, r.status,
				r.author_id, u.username, r.created_at, r.updated_at,
				(SELECT COUNT(*) FROM comments WHERE review_id = r.id) as comment_count
			  FROM reviews r JOIN users u ON r.author_id = u.id`
	countQuery := "SELECT COUNT(*) FROM reviews"
	args := []interface{}{}
	countArgs := []interface{}{}

	if req.AuthorId != "" {
		query += " WHERE r.author_id = ?"
		countQuery += " WHERE author_id = ?"
		args = append(args, req.AuthorId)
		countArgs = append(countArgs, req.AuthorId)
	}
	if req.Status != "" {
		if len(args) > 0 {
			query += " AND r.status = ?"
			countQuery += " AND status = ?"
		} else {
			query += " WHERE r.status = ?"
			countQuery += " WHERE status = ?"
		}
		args = append(args, req.Status)
		countArgs = append(countArgs, req.Status)
	}

	query += " ORDER BY r.created_at DESC LIMIT ? OFFSET ?"
	args = append(args, limit, req.Offset)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, status.Error(codes.Internal, "database error")
	}
	defer rows.Close()

	var reviews []*Review
	for rows.Next() {
		var r Review
		var desc sql.NullString
		if err := rows.Scan(&r.Id, &r.Title, &desc, &r.CodeContent, &r.Language, &r.Status,
			&r.AuthorId, &r.AuthorName, &r.CreatedAt, &r.UpdatedAt, &r.CommentCount); err != nil {
			continue
		}
		if desc.Valid {
			r.Description = desc.String
		}
		reviews = append(reviews, &r)
	}

	var total int32
	s.db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total)

	return &ListReviewsResponse{Reviews: reviews, Total: total}, nil
}

func (s *Service) AddComment(ctx context.Context, req *AddCommentRequest) (*Comment, error) {
	if req.ReviewId == "" || req.Content == "" {
		return nil, status.Error(codes.InvalidArgument, "review_id and content are required")
	}

	commentID := uuid.New().String()
	var parentID interface{}
	if req.ParentId != "" {
		parentID = req.ParentId
	}

	_, err := s.db.ExecContext(ctx,
		"INSERT INTO comments (id, review_id, author_id, line_number, content, parent_id) VALUES (?, ?, ?, ?, ?, ?)",
		commentID, req.ReviewId, req.AuthorId, req.LineNumber, req.Content, parentID,
	)
	if err != nil {
		log.Printf("AddComment error: %v", err)
		return nil, status.Error(codes.Internal, "failed to add comment")
	}

	// Get author name
	var authorName string
	s.db.QueryRowContext(ctx, "SELECT username FROM users WHERE id = ?", req.AuthorId).Scan(&authorName)

	// Publish event
	event := rabbitmq.CommentEvent{
		ReviewID:   req.ReviewId,
		AuthorID:   req.AuthorId,
		AuthorName: authorName,
		CommentID:  commentID,
		LineNumber: int(req.LineNumber),
		Content:    req.Content,
	}
	if err := s.mq.Publish(rabbitmq.QueueCommentAdded, event); err != nil {
		log.Printf("Failed to publish comment.added event: %v", err)
	}

	return &Comment{
		Id:         commentID,
		ReviewId:   req.ReviewId,
		AuthorId:   req.AuthorId,
		AuthorName: authorName,
		LineNumber: req.LineNumber,
		Content:    req.Content,
		ParentId:   req.ParentId,
	}, nil
}

func (s *Service) ListComments(ctx context.Context, req *ListCommentsRequest) (*ListCommentsResponse, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT c.id, c.review_id, c.author_id, u.username, c.line_number, c.content, 
				COALESCE(c.parent_id, '') as parent_id, c.created_at
		 FROM comments c JOIN users u ON c.author_id = u.id 
		 WHERE c.review_id = ? ORDER BY c.created_at ASC`,
		req.ReviewId,
	)
	if err != nil {
		return nil, status.Error(codes.Internal, "database error")
	}
	defer rows.Close()

	var comments []*Comment
	for rows.Next() {
		var c Comment
		if err := rows.Scan(&c.Id, &c.ReviewId, &c.AuthorId, &c.AuthorName,
			&c.LineNumber, &c.Content, &c.ParentId, &c.CreatedAt); err != nil {
			continue
		}
		comments = append(comments, &c)
	}

	return &ListCommentsResponse{Comments: comments}, nil
}

func (s *Service) UpdateReviewStatus(ctx context.Context, req *UpdateStatusRequest) (*Review, error) {
	validStatuses := map[string]bool{"pending": true, "in_review": true, "approved": true, "changes_requested": true}
	if !validStatuses[req.Status] {
		return nil, status.Error(codes.InvalidArgument, "invalid status")
	}

	_, err := s.db.ExecContext(ctx,
		"UPDATE reviews SET status = ? WHERE id = ?",
		req.Status, req.ReviewId,
	)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to update status")
	}

	// Publish event
	event := rabbitmq.StatusChangedEvent{
		ReviewID:  req.ReviewId,
		Status:    req.Status,
		ChangedBy: req.UserId,
	}
	if err := s.mq.Publish(rabbitmq.QueueStatusChanged, event); err != nil {
		log.Printf("Failed to publish status changed event: %v", err)
	}

	return s.GetReview(ctx, &GetReviewRequest{ReviewId: req.ReviewId})
}

func (s *Service) AddAnalysisResult(ctx context.Context, req *AddAnalysisResultRequest) (*AnalysisResult, error) {
	resultID := uuid.New().String()
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO analysis_results (id, review_id, line_number, severity, message, rule_name) VALUES (?, ?, ?, ?, ?, ?)",
		resultID, req.ReviewId, req.LineNumber, req.Severity, req.Message, req.RuleName,
	)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to add analysis result")
	}

	return &AnalysisResult{
		Id:         resultID,
		ReviewId:   req.ReviewId,
		LineNumber: req.LineNumber,
		Severity:   req.Severity,
		Message:    req.Message,
		RuleName:   req.RuleName,
	}, nil
}
