package auth

import (
	"fmt"
	"net/http"
	middleware "surveyserver/internal"
	"surveyserver/internal/database"
	validators "surveyserver/internal/domain/auth/validator"
	"surveyserver/internal/domain/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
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
	router.POST("/login", Login)
	router.POST("/register", Register)
}

func Login(c *gin.Context) {
	var loginRequest LoginRequest
	if err := c.ShouldBindJSON(&loginRequest); err != nil {
		translated := validators.TranslateValidationErrors(err)
		Error(c, http.StatusBadRequest, translated)
		return
	}

	// Find user by email
	var user User
	result := database.GetDB().Where("email = ?", loginRequest.Email).First(&user)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			Error(c, http.StatusBadRequest, "Invalid email or password")
			return
		}
		Error(c, http.StatusInternalServerError, "Failed to login")
		return
	}

	// Verify password
	if !utils.CheckPasswordHash(loginRequest.Password, user.Password) {
		Error(c, http.StatusBadRequest, "Invalid email or password")
		return
	}

	// TODO: Generate JWT token here
	Success(c, gin.H{
		"user_id": user.ID,
		"email":   user.Email,
		"role":    user.Role,
	}, "Login successful")
}

func Register(c *gin.Context) {
	var registerRequest RegisterRequest
	if err := c.ShouldBindJSON(&registerRequest); err != nil {
		fmt.Println("err: ", err)
		translated := validators.TranslateValidationErrors(err)
		Error(c, http.StatusBadRequest, translated)
		return
	}

	// Check if user already exists
	var existingUser User
	result := database.GetDB().Where("email = ?", registerRequest.Email).First(&existingUser)
	if result.Error == nil {
		Error(c, http.StatusConflict, "Email already exists")
		return
	}
	if result.Error != gorm.ErrRecordNotFound {
		Error(c, http.StatusInternalServerError, "Failed to check user")
		return
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(registerRequest.Password)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	// Create user
	user := User{
		Email:    registerRequest.Email,
		Password: hashedPassword,
		Role:     registerRequest.Role,
	}

	result = database.GetDB().Create(&user)
	if result.Error != nil {
		Error(c, http.StatusInternalServerError, "Failed to create user")
		return
	}

	Success(c, gin.H{
		"user_id": user.ID,
		"email":   user.Email,
		"role":    user.Role,
	}, "User registered successfully")
}
