package interfaces

import (
	"context"

	"auth/internal/models"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type UserRepository interface {
	FindByPhoneNumber(ctx context.Context, phoneNumber string) (*models.User, error)
	Create(ctx context.Context, user *models.User) error
	CountUsers(ctx context.Context) (int64, error)
}

type OTPRepository interface {
	Create(ctx context.Context, otp *models.OTP) error
	FindValidOTP(ctx context.Context, phoneNumber, code string) (*models.OTP, error)
	DeleteByID(ctx context.Context, id bson.ObjectID) error
	DeleteByPhoneNumber(ctx context.Context, phoneNumber string) error
}
