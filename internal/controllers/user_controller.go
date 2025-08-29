package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type UserController struct{}

func NewUserController() *UserController {
	return &UserController{}
}

func (ctrl *UserController) GetProfile(c *gin.Context) {
	userID, _ := c.Get("user_id")
	phoneNumber, _ := c.Get("phone_number")
	role, _ := c.Get("role")

	c.JSON(http.StatusOK, gin.H{
		"message":      "This is user route - authentication required",
		"user_id":      userID,
		"phone_number": phoneNumber,
		"role":         role,
		"time":         time.Now(),
	})
}

func (ctrl *UserController) PublicRoute(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "This is public route - no authentication required!",
		"time":    time.Now(),
	})
}
