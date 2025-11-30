package auth

import (
	middleware "surveyserver/internal"

	"github.com/gin-gonic/gin"
)

func Error(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{
		"success": false,
		"data":    nil,
		"message": message,
	})
}

func Success(c *gin.Context, data interface{}, message string) {
	c.JSON(200, gin.H{
		"success": true,
		"data":    data,
		"message": message,
	})
}

func RegisterAuthRoutes(router *gin.Engine) {
	router.Use(middleware.CORSMiddleware())
	router.POST("/auth/login", Login)
	router.POST("/auth/refresh", RefreshTokenAuth)
	router.POST("/auth/register", Register)
	// Protected route - requires JWT

}

func RegisterUserRoutes(router *gin.Engine) {
	router.Use(middleware.CORSMiddleware())
	authGroup := router.Group("/users")
	authGroup.Use(middleware.JWTAuthMiddleware())
	{
		authGroup.GET("/features", GetUserFeatures)
	}
}
