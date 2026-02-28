package gateway

import (
	"context"
	"encoding/json"
	"io"
	"net/http"

	"codereview/internal/notification"
	"codereview/internal/review"
	"codereview/internal/user"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Handlers struct {
	userConn  *grpc.ClientConn
	revConn   *grpc.ClientConn
	notifConn *grpc.ClientConn
	wsHub     *WSHub
}

func NewHandlers(userAddr, reviewAddr, notifAddr string, wsHub *WSHub) (*Handlers, error) {
	userConn, err := grpc.NewClient(userAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	revConn, err := grpc.NewClient(reviewAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	notifConn, err := grpc.NewClient(notifAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	return &Handlers{
		userConn:  userConn,
		revConn:   revConn,
		notifConn: notifConn,
		wsHub:     wsHub,
	}, nil
}

func (h *Handlers) Close() {
	h.userConn.Close()
	h.revConn.Close()
	h.notifConn.Close()
}

// === Auth Handlers ===

func (h *Handlers) Register(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	req := &user.RegisterRequest{Username: body.Username, Email: body.Email, Password: body.Password}
	resp := &user.RegisterResponse{}

	err := h.userConn.Invoke(context.Background(), "/user.UserService/Register", req, resp)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, resp)
}

func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	req := &user.LoginRequest{Email: body.Email, Password: body.Password}
	resp := &user.LoginResponse{}

	err := h.userConn.Invoke(context.Background(), "/user.UserService/Login", req, resp)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

func (h *Handlers) GetProfile(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")

	req := &user.GetProfileRequest{UserId: userID}
	resp := &user.UserProfile{}

	err := h.userConn.Invoke(context.Background(), "/user.UserService/GetProfile", req, resp)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "user not found"})
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

// === Review Handlers ===

func (h *Handlers) CreateReview(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")

	var body struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		CodeContent string `json:"code_content"`
		Language    string `json:"language"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	req := &review.CreateReviewRequest{
		Title: body.Title, Description: body.Description,
		CodeContent: body.CodeContent, Language: body.Language,
		AuthorId: userID,
	}
	resp := &review.Review{}

	err := h.revConn.Invoke(context.Background(), "/review.ReviewService/CreateReview", req, resp)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	// Broadcast via WebSocket
	h.wsHub.Send(WSMessage{Type: "review_created", Payload: resp})

	writeJSON(w, http.StatusCreated, resp)
}

func (h *Handlers) ListReviews(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	authorID := r.URL.Query().Get("author_id")

	req := &review.ListReviewsRequest{
		AuthorId: authorID, Status: status, Limit: 50, Offset: 0,
	}
	resp := &review.ListReviewsResponse{}

	err := h.revConn.Invoke(context.Background(), "/review.ReviewService/ListReviews", req, resp)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

func (h *Handlers) GetReview(w http.ResponseWriter, r *http.Request) {
	reviewID := r.PathValue("id")

	req := &review.GetReviewRequest{ReviewId: reviewID}
	resp := &review.Review{}

	err := h.revConn.Invoke(context.Background(), "/review.ReviewService/GetReview", req, resp)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "review not found"})
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

func (h *Handlers) AddComment(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	reviewID := r.PathValue("id")

	var body struct {
		LineNumber int32  `json:"line_number"`
		Content    string `json:"content"`
		ParentID   string `json:"parent_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	req := &review.AddCommentRequest{
		ReviewId: reviewID, AuthorId: userID,
		LineNumber: body.LineNumber, Content: body.Content,
		ParentId: body.ParentID,
	}
	resp := &review.Comment{}

	err := h.revConn.Invoke(context.Background(), "/review.ReviewService/AddComment", req, resp)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	// Broadcast comment via WebSocket
	h.wsHub.Send(WSMessage{Type: "comment_added", Payload: resp})

	writeJSON(w, http.StatusCreated, resp)
}

func (h *Handlers) ListComments(w http.ResponseWriter, r *http.Request) {
	reviewID := r.PathValue("id")

	req := &review.ListCommentsRequest{ReviewId: reviewID}
	resp := &review.ListCommentsResponse{}

	err := h.revConn.Invoke(context.Background(), "/review.ReviewService/ListComments", req, resp)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

func (h *Handlers) UpdateReviewStatus(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	reviewID := r.PathValue("id")

	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	req := &review.UpdateStatusRequest{ReviewId: reviewID, Status: body.Status, UserId: userID}
	resp := &review.Review{}

	err := h.revConn.Invoke(context.Background(), "/review.ReviewService/UpdateReviewStatus", req, resp)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	h.wsHub.Send(WSMessage{Type: "status_changed", Payload: resp})

	writeJSON(w, http.StatusOK, resp)
}

// === Notification Handlers ===

func (h *Handlers) GetNotifications(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")

	req := &notification.GetNotificationsRequest{UserId: userID, Limit: 50}
	resp := &notification.NotificationsResponse{}

	err := h.notifConn.Invoke(context.Background(), "/notification.NotificationService/GetNotifications", req, resp)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

func (h *Handlers) MarkNotificationRead(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	notifID := r.PathValue("id")

	req := &notification.MarkReadRequest{NotificationId: notifID, UserId: userID}
	resp := &notification.Empty{}

	err := h.notifConn.Invoke(context.Background(), "/notification.NotificationService/MarkAsRead", req, resp)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// === Analysis Results Handler ===

func (h *Handlers) GetAnalysisResults(w http.ResponseWriter, r *http.Request) {
	// Query analysis results directly from review service
	reviewID := r.PathValue("id")
	_ = reviewID
	// For simplicity, analysis results are included when fetching review detail
	writeJSON(w, http.StatusOK, map[string]string{"status": "included in review detail"})
}

// === WebSocket Handler ===

func (h *Handlers) WebSocket(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		// Try query param for WebSocket (can't send headers)
		userID = r.URL.Query().Get("user_id")
	}
	if userID == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	h.wsHub.HandleWebSocket(w, r, userID)
}

// === Helpers ===

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func readBody(r *http.Request) ([]byte, error) {
	return io.ReadAll(r.Body)
}
