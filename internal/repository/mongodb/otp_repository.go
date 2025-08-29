package mongodb

import (
	"context"
	"time"

	"auth/internal/models"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type OTPRepository struct {
	collection *mongo.Collection
}

func NewOTPRepository(db *mongo.Database) *OTPRepository {
	return &OTPRepository{
		collection: db.Collection("otps"),
	}
}

func (r *OTPRepository) Create(ctx context.Context, otp *models.OTP) error {
	_, err := r.collection.InsertOne(ctx, otp)
	return err
}

func (r *OTPRepository) FindValidOTP(ctx context.Context, phoneNumber, code string) (*models.OTP, error) {
	var otp models.OTP
	filter := bson.M{
		"phone_number": phoneNumber,
		"code":         code,
		"expires_at":   bson.M{"$gt": time.Now()},
	}
	err := r.collection.FindOne(ctx, filter).Decode(&otp)
	if err != nil {
		return nil, err
	}
	return &otp, nil
}

func (r *OTPRepository) DeleteByID(ctx context.Context, id bson.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

func (r *OTPRepository) DeleteByPhoneNumber(ctx context.Context, phoneNumber string) error {
	_, err := r.collection.DeleteMany(ctx, bson.M{"phone_number": phoneNumber})
	return err
}
