package controllers

import (
	"context"
	"net/http"
	"time"

	"auth/internal/repository/interfaces"

	"github.com/gin-gonic/gin"
)

type AdminController struct {
	userRepo interfaces.UserRepository
}

func NewAdminController(userRepo interfaces.UserRepository) *AdminController {
	return &AdminController{
		userRepo: userRepo,
	}
}

func (ctrl *AdminController) GetUsers(c *gin.Context) {
	userID, _ := c.Get("user_id")
	phoneNumber, _ := c.Get("phone_number")

	count, _ := ctrl.userRepo.CountUsers(context.TODO())

	c.JSON(http.StatusOK, gin.H{
		"message":     "This is admin route - admin role required!",
		"admin_id":    userID,
		"admin_phone": phoneNumber,
		"total_users": count,
		"time":        time.Now(),
	})
}
