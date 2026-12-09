package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/khabar-dabar/mill-api/internal/auth"
	"github.com/khabar-dabar/mill-api/internal/config"
	"github.com/khabar-dabar/mill-api/internal/models"
	"go.uber.org/zap"
)

func AuthMiddleware(cfg *config.Config, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, models.ErrorResponse{
				Success:   false,
				Message:   "Authorization header is missing",
				Error:     "MISSING_TOKEN",
				Timestamp: time.Now(),
			})
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, models.ErrorResponse{
				Success:   false,
				Message:   "Invalid authorization header format",
				Error:     "INVALID_TOKEN_FORMAT",
				Timestamp: time.Now(),
			})
			c.Abort()
			return
		}

		tokenString := parts[1]

		claims, err := auth.ValidateToken(tokenString, cfg)
		if err != nil {
			logger.Debug("Token validation failed", zap.Error(err))
			c.JSON(http.StatusUnauthorized, models.ErrorResponse{
				Success:   false,
				Message:   "Invalid or expired token",
				Error:     "INVALID_TOKEN",
				Timestamp: time.Now(),
			})
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("email", claims.Email)
		c.Set("role", claims.Role)
		c.Set("permissions", claims.Permissions)
		c.Set("claims", claims)

		c.Next()
	}
}

func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists {
			c.JSON(http.StatusForbidden, models.ErrorResponse{
				Success:   false,
				Message:   "User role not found",
				Error:     "ROLE_NOT_FOUND",
				Timestamp: time.Now(),
			})
			c.Abort()
			return
		}

		if role != "admin" {
			c.JSON(http.StatusForbidden, models.ErrorResponse{
				Success:   false,
				Message:   "Admin access required",
				Error:     "INSUFFICIENT_PERMISSIONS",
				Timestamp: time.Now(),
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

func AdminOrSystemMiddleware(cfg *config.Config, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, models.ErrorResponse{
				Success:   false,
				Message:   "Authorization header is missing",
				Error:     "MISSING_TOKEN",
				Timestamp: time.Now(),
			})
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, models.ErrorResponse{
				Success:   false,
				Message:   "Invalid authorization header format",
				Error:     "INVALID_TOKEN_FORMAT",
				Timestamp: time.Now(),
			})
			c.Abort()
			return
		}

		tokenString := parts[1]

		// Check if it's admin API token (for system operations)
		if tokenString == cfg.AdminAPIToken {
			c.Set("role", "admin")
			c.Set("user_id", uint(0)) // System token
			c.Next()
			return
		}

		// Otherwise validate as regular JWT
		claims, err := auth.ValidateToken(tokenString, cfg)
		if err != nil {
			logger.Debug("Token validation failed", zap.Error(err))
			c.JSON(http.StatusUnauthorized, models.ErrorResponse{
				Success:   false,
				Message:   "Invalid or expired token",
				Error:     "INVALID_TOKEN",
				Timestamp: time.Now(),
			})
			c.Abort()
			return
		}

		if claims.Role != "admin" {
			c.JSON(http.StatusForbidden, models.ErrorResponse{
				Success:   false,
				Message:   "Admin access required",
				Error:     "INSUFFICIENT_PERMISSIONS",
				Timestamp: time.Now(),
			})
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("role", claims.Role)
		c.Next()
	}
}
