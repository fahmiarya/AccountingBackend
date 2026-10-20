package middleware

import (
	"log"
	"net/http"

	"accounting-go/internal/dto"

	"github.com/gin-gonic/gin"
)

// Recovery recovers from panics and returns standard JSON error without leaking internals
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("[PANIC RECOVERED] %v", r)
				c.AbortWithStatusJSON(http.StatusInternalServerError, dto.Fail(
					"INTERNAL_SERVER_ERROR",
					"An unexpected error occurred. Please try again later.",
				))
			}
		}()
		c.Next()
	}
}
