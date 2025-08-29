package controllers

import (
	"fmt"
	"net/http"

	"auth/internal/models"
	"auth/internal/services"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	authService *services.AuthService
}

func NewAuthController(authService *services.AuthService) *AuthController {
	return &AuthController{
		authService: authService,
	}
}

func (ctrl *AuthController) SendOTP(c *gin.Context) {
	var req models.SendOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   err.Error(),
			"message": "Please send valid body",
		})
		return
	}

	code, err := ctrl.authService.SendOTP(c.Request.Context(), req.PhoneNumber, req.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to send OTP",
		})
		return
	}

	fmt.Printf("OTP for %s: %s \n", req.PhoneNumber, code)
	c.JSON(http.StatusOK, gin.H{
		"phone_number": req.PhoneNumber,
		"message":      "OTP sent successfully",
	})
}

func (ctrl *AuthController) VerifyOTP(c *gin.Context) {
	var req models.VerifyOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	authResponse, err := ctrl.authService.VerifyOTP(c.Request.Context(), req.PhoneNumber, req.Code, req.Email)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, authResponse)
}
