package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type User struct {
	ID          bson.ObjectID `bson:"_id,omitempty" json:"id"`
	PhoneNumber string        `bson:"phone_number" json:"phone_number"`
	Role        string        `bson:"role" json:"role"`
	Email       string        `bson:"email" json:"email"`
	CreatedAt   time.Time     `bson:"created_at" json:"created_at"`
}

type OTP struct {
	ID          bson.ObjectID `bson:"_id,omitempty"`
	PhoneNumber string        `bson:"phone_number"`
	Code        string        `bson:"code"`
	Email       string        `bson:"email"`
	ExpiresAt   time.Time     `bson:"expires_at"`
	CreatedAt   time.Time     `bson:"created_at"`
}

// Request/Response models
type SendOTPRequest struct {
	PhoneNumber string `json:"phone_number" binding:"required"`
	Email       string `json:"email" binding:"required,email"`
}

type VerifyOTPRequest struct {
	PhoneNumber string `json:"phone_number" binding:"required"`
	Code        string `json:"code" binding:"required"`
	Email       string `json:"email"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}
