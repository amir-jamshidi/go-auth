package services

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"time"

	"auth/internal/models"
	"auth/internal/repository/interfaces"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

type AuthService struct {
	userRepo interfaces.UserRepository
	otpRepo  interfaces.OTPRepository
	jwtSvc   *JWTService
	emailSvc *EmailService
}

func NewAuthService(userRepo interfaces.UserRepository, otpRepo interfaces.OTPRepository, jwtSvc *JWTService, emailSvc *EmailService) *AuthService {
	return &AuthService{
		userRepo: userRepo,
		otpRepo:  otpRepo,
		jwtSvc:   jwtSvc,
		emailSvc: emailSvc,
	}
}

func (s *AuthService) SendOTP(ctx context.Context, phoneNumber, email string) (string, error) {
	// Generate OTP
	code := s.generateOTP()

	// Delete existing OTPs for this phone number
	s.otpRepo.DeleteByPhoneNumber(ctx, phoneNumber)

	// Create new OTP
	otp := &models.OTP{
		PhoneNumber: phoneNumber,
		Code:        code,
		Email:       email,
		ExpiresAt:   time.Now().Add(5 * time.Minute),
		CreatedAt:   time.Now(),
	}

	err := s.otpRepo.Create(ctx, otp)
	if err != nil {
		return "", fmt.Errorf("failed to save OTP: %w", err)
	}

	// Send email
	err = s.emailSvc.SendOTP(email, code)
	if err != nil {
		return "", fmt.Errorf("failed to send email: %w", err)
	}

	return code, nil
}

func (s *AuthService) VerifyOTP(ctx context.Context, phoneNumber, code, email string) (*models.AuthResponse, error) {
	// Find valid OTP
	otp, err := s.otpRepo.FindValidOTP(ctx, phoneNumber, code)
	if err != nil {
		return nil, fmt.Errorf("invalid or expired OTP")
	}

	// Delete used OTP
	s.otpRepo.DeleteByID(ctx, otp.ID)

	// Find or create user
	user, err := s.userRepo.FindByPhoneNumber(ctx, phoneNumber)
	if err == mongo.ErrNoDocuments {
		// Create new user
		user = &models.User{
			PhoneNumber: phoneNumber,
			Email:       email,
			Role:        "user",
			CreatedAt:   time.Now(),
		}

		// Check if this is the first user (make admin)
		count, _ := s.userRepo.CountUsers(ctx)
		if count == 0 {
			user.Role = "admin"
		}

		err = s.userRepo.Create(ctx, user)
		if err != nil {
			return nil, fmt.Errorf("failed to create user: %w", err)
		}
	} else if err != nil {
		return nil, fmt.Errorf("failed to find user: %w", err)
	}

	// Generate JWT token
	token, err := s.jwtSvc.GenerateToken(*user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return &models.AuthResponse{
		Token: token,
		User:  *user,
	}, nil
}

func (s *AuthService) generateOTP() string {
	max := big.NewInt(999999)
	n, _ := rand.Int(rand.Reader, max)
	return fmt.Sprintf("%06d", n.Int64())
}
