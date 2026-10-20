package routes

import (
	"net/http"

	"accounting-go/internal/controllers"
	"accounting-go/internal/database"
	"accounting-go/internal/dto"
	"accounting-go/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter(db *database.Database) *gin.Engine {
	router := gin.New()

	// Apply global middlewares
	router.Use(middleware.Logger())
	router.Use(middleware.Recovery())
	router.Use(middleware.CORS())

	// Root endpoint
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, dto.Success(gin.H{
			"app":     "Core Accounting App Backend",
			"version": "v1.0.0",
		}, "API is running"))
	})

	// API v1 group
	v1 := router.Group("/api/v1")
	{
		healthController := controllers.NewHealthController(db)
		v1.GET("/health", healthController.HealthCheck)
	}

	// 404 Not Found Handler
	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, dto.Fail("NOT_FOUND", "The requested resource was not found"))
	})

	return router
}
