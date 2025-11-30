package auth

import (
	"fmt"
	"net/http"
	"surveyserver/internal/database"
	validators "surveyserver/internal/domain/auth/validator"
	"surveyserver/internal/domain/utils"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Login(c *gin.Context) {
	var loginRequest LoginRequest
	if err := c.ShouldBindJSON(&loginRequest); err != nil {
		translated := validators.TranslateValidationErrors(err)
		Error(c, http.StatusOK, translated)
		return
	}

	// Find user by email
	var user User
	result := database.GetDB().Where("email = ?", loginRequest.Email).First(&user)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			Error(c, http.StatusOK, "user not found")
			return
		}
		Error(c, http.StatusInternalServerError, "Failed to login")
		return
	}

	// Verify password
	if !utils.CheckPasswordHash(loginRequest.Password, user.Password) {
		Error(c, http.StatusOK, "invalid password")
		return
	}

	// Generate access token
	accessToken, err := utils.GenerateAccessToken(user.ID, user.Email, string(user.Role))
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to generate access token")
		return
	}

	// Generate refresh token
	refreshToken, err := utils.GenerateRefreshToken(user.ID)
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to generate refresh token")
		return
	}

	// Store refresh token in database
	refreshTokenRecord := RefreshToken{
		Token:     refreshToken,
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
		IsRevoked: false,
	}
	database.GetDB().Create(&refreshTokenRecord)

	features := GetFeaturesByRole(user.Role)
	featureStrings := make([]string, len(features))
	for i, f := range features {
		featureStrings[i] = string(f)
	}

	Success(c, gin.H{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"user": gin.H{
			"id":       user.ID,
			"email":    user.Email,
			"role":     user.Role,
			"features": featureStrings,
		},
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

func RefreshTokenAuth(c *gin.Context) {
	var req RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, "Refresh token is required")
		return
	}

	// Validate refresh token
	userID, err := utils.ValidateRefreshToken(req.RefreshToken)
	if err != nil {
		Error(c, http.StatusUnauthorized, "Invalid refresh token")
		return
	}

	// Check if token exists and is not revoked
	var tokenRecord RefreshToken
	result := database.GetDB().Where("token = ? AND is_revoked = ?", req.RefreshToken, false).First(&tokenRecord)
	if result.Error != nil {
		Error(c, http.StatusUnauthorized, "Refresh token not found or revoked")
		return
	}

	// Check if token is expired
	if time.Now().After(tokenRecord.ExpiresAt) {
		Error(c, http.StatusUnauthorized, "Refresh token expired")
		return
	}

	// Get user
	var user User
	result = database.GetDB().First(&user, userID)
	if result.Error != nil {
		Error(c, http.StatusNotFound, "User not found")
		return
	}

	// Generate new access token
	accessToken, err := utils.GenerateAccessToken(user.ID, user.Email, string(user.Role))
	if err != nil {
		Error(c, http.StatusInternalServerError, "Failed to generate access token")
		return
	}

	Success(c, gin.H{
		"access_token": accessToken,
	}, "Token refreshed successfully")
}

func GetUserFeatures(c *gin.Context) {
	// Get user from context (set by JWT middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		Error(c, http.StatusUnauthorized, "User not authenticated")
		return
	}

	// Get user from database
	var user User
	result := database.GetDB().First(&user, userID)
	if result.Error != nil {
		Error(c, http.StatusNotFound, "User not found")
		return
	}

	// Get features for user's role
	features := GetFeaturesByRole(user.Role)

	// Convert to strings
	featureStrings := make([]string, len(features))
	for i, f := range features {
		featureStrings[i] = string(f)
	}

	Success(c, gin.H{
		"features": featureStrings,
		"role":     user.Role,
	}, "Features retrieved successfully")
}
