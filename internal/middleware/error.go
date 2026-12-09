package middleware

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/khabar-dabar/mill-api/internal/models"
	"go.uber.org/zap"
)

func ErrorMiddleware(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// Check if there were any errors
		if len(c.Errors) > 0 {
			for _, err := range c.Errors {
				logger.Error("Request error", zap.Error(err))
			}

			lastErr := c.Errors.Last()
			errMsg := lastErr.Error()

			// Determine status code
			statusCode := http.StatusInternalServerError
			if c.Writer.Status() != http.StatusOK && c.Writer.Status() != 0 {
				statusCode = c.Writer.Status()
			}

			c.JSON(statusCode, models.ErrorResponse{
				Success:   false,
				Message:   errMsg,
				Error:     "INTERNAL_ERROR",
				Timestamp: time.Now(),
			})
		}
	}
}

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
