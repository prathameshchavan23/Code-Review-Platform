package user

import (
	"context"
	"database/sql"
	"log"

	"codereview/pkg/auth"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Service struct {
	db        *sql.DB
	jwtSecret string
	UnimplementedUserServiceServer
}

func NewService(db *sql.DB, jwtSecret string) *Service {
	return &Service{db: db, jwtSecret: jwtSecret}
}

func (s *Service) Register(ctx context.Context, req *RegisterRequest) (*RegisterResponse, error) {
	if req.Username == "" || req.Email == "" || req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "username, email, and password are required")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to hash password")
	}

	userID := uuid.New().String()

	_, err = s.db.ExecContext(ctx,
		"INSERT INTO users (id, username, email, password_hash) VALUES (?, ?, ?, ?)",
		userID, req.Username, req.Email, string(hashedPassword),
	)
	if err != nil {
		log.Printf("Register error: %v", err)
		return nil, status.Error(codes.AlreadyExists, "username or email already exists")
	}

	token, err := auth.GenerateToken(userID, req.Username, s.jwtSecret)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to generate token")
	}

	return &RegisterResponse{
		Token: token,
		User: &UserProfile{
			Id:       userID,
			Username: req.Username,
			Email:    req.Email,
		},
	}, nil
}

func (s *Service) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	if req.Email == "" || req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "email and password are required")
	}

	var id, username, email, passwordHash string
	err := s.db.QueryRowContext(ctx,
		"SELECT id, username, email, password_hash FROM users WHERE email = ?",
		req.Email,
	).Scan(&id, &username, &email, &passwordHash)
	if err == sql.ErrNoRows {
		return nil, status.Error(codes.NotFound, "invalid credentials")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "database error")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)); err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid credentials")
	}

	token, err := auth.GenerateToken(id, username, s.jwtSecret)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to generate token")
	}

	return &LoginResponse{
		Token: token,
		User: &UserProfile{
			Id:       id,
			Username: username,
			Email:    email,
		},
	}, nil
}

func (s *Service) GetProfile(ctx context.Context, req *GetProfileRequest) (*UserProfile, error) {
	if req.UserId == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	var id, username, email string
	var avatarURL sql.NullString
	var createdAt string

	err := s.db.QueryRowContext(ctx,
		"SELECT id, username, email, avatar_url, created_at FROM users WHERE id = ?",
		req.UserId,
	).Scan(&id, &username, &email, &avatarURL, &createdAt)
	if err == sql.ErrNoRows {
		return nil, status.Error(codes.NotFound, "user not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "database error")
	}

	profile := &UserProfile{
		Id:        id,
		Username:  username,
		Email:     email,
		CreatedAt: createdAt,
	}
	if avatarURL.Valid {
		profile.AvatarUrl = avatarURL.String
	}

	return profile, nil
}
