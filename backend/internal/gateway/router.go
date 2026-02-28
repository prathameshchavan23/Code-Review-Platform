package gateway

import (
	"net/http"
)

func NewRouter(h *Handlers, jwtSecret string) http.Handler {
	mux := http.NewServeMux()
	authMW := AuthMiddleware(jwtSecret)

	// Public routes (no auth required) - /o prefix
	mux.HandleFunc("POST /o/register", h.Register)
	mux.HandleFunc("POST /o/login", h.Login)

	// Protected routes - /r prefix
	protectedMux := http.NewServeMux()
	protectedMux.HandleFunc("GET /r/users/me", h.GetProfile)
	protectedMux.HandleFunc("POST /r/reviews", h.CreateReview)
	protectedMux.HandleFunc("GET /r/reviews", h.ListReviews)
	protectedMux.HandleFunc("GET /r/reviews/{id}", h.GetReview)
	protectedMux.HandleFunc("POST /r/reviews/{id}/comments", h.AddComment)
	protectedMux.HandleFunc("GET /r/reviews/{id}/comments", h.ListComments)
	protectedMux.HandleFunc("PUT /r/reviews/{id}/status", h.UpdateReviewStatus)
	protectedMux.HandleFunc("GET /r/notifications", h.GetNotifications)
	protectedMux.HandleFunc("PUT /r/notifications/{id}/read", h.MarkNotificationRead)

	// Mount all protected routes under /r/
	mux.Handle("/r/", authMW(protectedMux))

	// WebSocket (uses query param auth)
	mux.HandleFunc("GET /ws", h.WebSocket)

	return CORSMiddleware(mux)
}
