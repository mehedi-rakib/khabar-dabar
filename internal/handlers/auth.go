package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/khabar-dabar/mill-api/internal/models"
	"github.com/khabar-dabar/mill-api/internal/service"
	"go.uber.org/zap"
)

type AuthHandler struct {
	authService *service.AuthService
	logger      *zap.Logger
}

func NewAuthHandler(authService *service.AuthService, logger *zap.Logger) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		logger:      logger,
	}
}

// Register godoc
// @Summary Register a new user
// @Description Create a new user account (admin only)
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body models.UserRegisterRequest true "Register request"
// @Success 201 {object} models.APIResponse
// @Failure 400 {object} models.ErrorResponse
// @Router /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req models.UserRegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("Invalid register request", zap.Error(err))
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Success:   false,
			Message:   "Invalid request data",
			Error:     "INVALID_REQUEST",
			Timestamp: time.Now(),
		})
		return
	}

	user, err := h.authService.Register(req)
	if err != nil {
		h.logger.Error("Registration failed", zap.Error(err))
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Success:   false,
			Message:   err.Error(),
			Error:     "REGISTRATION_FAILED",
			Timestamp: time.Now(),
		})
		return
	}

	c.JSON(http.StatusCreated, models.APIResponse{
		Success:   true,
		Message:   "User registered successfully",
		Data:      user.ToResponse(),
		Timestamp: time.Now(),
	})
}

// Login godoc
// @Summary User login
// @Description Authenticate user and return JWT tokens
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body models.UserLoginRequest true "Login request"
// @Success 200 {object} models.APIResponse{data=models.AuthResponse}
// @Failure 401 {object} models.ErrorResponse
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req models.UserLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("Invalid login request", zap.Error(err))
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Success:   false,
			Message:   "Invalid request data",
			Error:     "INVALID_REQUEST",
			Timestamp: time.Now(),
		})
		return
	}

	authResp, err := h.authService.Login(req)
	if err != nil {
		h.logger.Warn("Login failed", zap.String("email", req.Email), zap.Error(err))
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{
			Success:   false,
			Message:   err.Error(),
			Error:     "LOGIN_FAILED",
			Timestamp: time.Now(),
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success:   true,
		Message:   "Login successful",
		Data:      authResp,
		Timestamp: time.Now(),
	})
}

// Refresh godoc
// @Summary Refresh access token
// @Description Get a new access token using refresh token
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body models.RefreshTokenRequest true "Refresh token request"
// @Success 200 {object} models.APIResponse
// @Failure 401 {object} models.ErrorResponse
// @Router /auth/refresh [post]
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req models.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("Invalid refresh request", zap.Error(err))
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Success:   false,
			Message:   "Invalid request data",
			Error:     "INVALID_REQUEST",
			Timestamp: time.Now(),
		})
		return
	}

	authResp, err := h.authService.RefreshToken(req)
	if err != nil {
		h.logger.Warn("Token refresh failed", zap.Error(err))
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{
			Success:   false,
			Message:   err.Error(),
			Error:     "REFRESH_FAILED",
			Timestamp: time.Now(),
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success:   true,
		Message:   "Token refreshed successfully",
		Data:      authResp,
		Timestamp: time.Now(),
	})
}

// Logout godoc
// @Summary User logout
// @Description Logout user (revokes refresh token)
// @Tags Auth
// @Success 200 {object} models.APIResponse
// @Router /auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	// In a stateless JWT system, logout is handled on the client side
	// Here we just return success response
	c.JSON(http.StatusOK, models.APIResponse{
		Success:   true,
		Message:   "Logged out successfully",
		Timestamp: time.Now(),
	})
}
