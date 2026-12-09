package service

import (
	"encoding/json"
	"fmt"

	"github.com/khabar-dabar/mill-api/internal/auth"
	"github.com/khabar-dabar/mill-api/internal/config"
	"github.com/khabar-dabar/mill-api/internal/models"
	"github.com/khabar-dabar/mill-api/internal/repository"
	"go.uber.org/zap"
	"gorm.io/datatypes"
)

type AuthService struct {
	userRepo *repository.UserRepository
	cfg      *config.Config
	logger   *zap.Logger
}

func NewAuthService(userRepo *repository.UserRepository, cfg *config.Config, logger *zap.Logger) *AuthService {
	return &AuthService{
		userRepo: userRepo,
		cfg:      cfg,
		logger:   logger,
	}
}

func (s *AuthService) Register(req models.UserRegisterRequest, adminUserID *uint) (*models.User, error) {
	// Check if email already exists
	exists, err := s.userRepo.IsEmailExists(req.Email)
	if err != nil {
		return nil, fmt.Errorf("failed to check email: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("email already registered")
	}

	// RBAC: Only admins can register users, except for the first user
	userCount, err := s.userRepo.GetUserCount()
	if err == nil && userCount > 0 && adminUserID == nil {
		// Not first user and not requesting from admin
		return nil, fmt.Errorf("only admins can register users")
	}
	if userCount > 0 && adminUserID != nil {
		// Verify requesting user is admin
		admin, err := s.userRepo.GetByID(*adminUserID)
		if err != nil || admin.Role != "admin" {
			return nil, fmt.Errorf("only admins can register users")
		}
	}

	// Hash password
	passwordHash, err := auth.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Set default permissions based on role
	var permissions []string
	switch req.Role {
	case "admin":
		permissions = []string{"users:create", "users:read", "users:update", "users:delete", "pricing:manage", "lunch:manage", "payments:manage", "whatsapp:send", "admin:*"}
	case "manager":
		permissions = []string{"users:read", "lunch:read_team", "payments:read_team"}
	case "staff":
		permissions = []string{"lunch:own", "payments:own"}
	default:
		permissions = []string{}
	}

	permBytes, _ := json.Marshal(permissions)

	user := &models.User{
		Name:         req.Name,
		Email:        req.Email,
		Phone:        req.Phone,
		PasswordHash: passwordHash,
		Role:         models.Role(req.Role),
		Permissions:  datatypes.JSON(permBytes),
		Active:       true,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	s.logger.Info("User registered successfully", zap.String("email", user.Email), zap.String("role", req.Role))
	return user, nil
}

func (s *AuthService) Login(req models.UserLoginRequest) (*models.AuthResponse, error) {
	user, err := s.userRepo.GetByEmail(req.Email)
	if err != nil {
		s.logger.Warn("Login attempt with non-existent email", zap.String("email", req.Email))
		return nil, fmt.Errorf("invalid credentials")
	}

	if !auth.VerifyPassword(user.PasswordHash, req.Password) {
		s.logger.Warn("Login attempt with wrong password", zap.String("email", req.Email))
		return nil, fmt.Errorf("invalid credentials")
	}

	// Generate tokens
	accessToken, err := auth.GenerateAccessToken(user, s.cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, err := auth.GenerateRefreshToken(user, s.cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	s.logger.Info("User logged in successfully", zap.String("email", user.Email))

	return &models.AuthResponse{
		Token:        accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(s.cfg.JWTExpireHours * 3600),
		User:         user.ToResponse(),
	}, nil
}

func (s *AuthService) RefreshToken(req models.RefreshTokenRequest) (*models.AuthResponse, error) {
	claims, err := auth.ValidateRefreshToken(req.RefreshToken, s.cfg)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	// Get user to regenerate access token with current permissions
	user, err := s.userRepo.GetByID(uint(claims.ID))
	if err != nil {
		s.logger.Warn("Token refresh failed - user not found", zap.Uint("user_id", uint(claims.ID)))
		return nil, fmt.Errorf("user not found")
	}

	// Verify user is still active
	if !user.Active {
		s.logger.Warn("Token refresh failed - user inactive", zap.String("email", user.Email))
		return nil, fmt.Errorf("user account is inactive")
	}

	// Generate new access token
	accessToken, err := auth.GenerateAccessToken(user, s.cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	return &models.AuthResponse{
		Token:     accessToken,
		ExpiresIn: int64(s.cfg.JWTExpireHours * 3600),
		User:      user.ToResponse(),
	}, nil
}
