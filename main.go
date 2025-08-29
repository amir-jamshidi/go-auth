package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"net/smtp"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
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

type JWTClaims struct {
	UserID      string `json:"user_id"`
	PhoneNumber string `json:"phone_number"`
	Role        string `json:"role"`
	// Email       string `json:"email"`
	jwt.RegisteredClaims
}

type EmailConfig struct {
	Host     string
	Port     string
	Username string
	Password string
}

var (
	clinet      *mongo.Client
	db          *mongo.Database
	jwtSecret   = []byte("SECRET_KEY")
	emailConfig EmailConfig
)

func main() {
	connectMongoDB()

	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found, using system envrioment variables")
	}

	initEmailConfig()

	r := gin.Default()

	auth := r.Group("/auth")
	{
		auth.POST("/send-otp", sendOTP)
		auth.POST("/verify-otp", verifyOTP)
	}

	api := r.Group("/api")
	{
		api.GET("/public", publicRoute)
		api.GET("/profile", authMiddleware(), userRoute)
	}

	admin := r.Group("/admin")
	{
		admin.GET("/users", authMiddleware(), adminMiddleware())
	}

	fmt.Println("Server Startinn on :8000")
	log.Fatal(r.Run(":8000"))

}

func initEmailConfig() {
	emailConfig = EmailConfig{
		Host:     getEnvOrDefault("EMAIL_HOST", "smtp.gmail.com"),
		Port:     getEnvOrDefault("EMAIL_PORT", "587"),
		Username: getEnvOrDefault("EMAIL_USER", ""),
		Password: getEnvOrDefault("EMAIL_PASSWORD", ""),
	}
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func connectMongoDB() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var err error
	client, err := mongo.Connect(options.Client().ApplyURI("mongodb://127.0.0.1:27017/auth"))
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}

	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatal("Failed to ping MongoDB:", err)
	}

	db = client.Database("auth_demo")
	fmt.Println("Connected to MongoDB!")
}

func sendOTP(c *gin.Context) {
	var req SendOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   err.Error(),
			"message": "Please Sned Valid Body",
		})
		return
	}

	code := generateOTP()

	otpCollection := db.Collection("otps")

	otp := OTP{
		PhoneNumber: req.PhoneNumber,
		Code:        code,
		ExpiresAt:   time.Now().Add(5 * time.Minute),
		CreatedAt:   time.Now(),
	}

	_, err := otpCollection.DeleteMany(context.TODO(), otp)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Falied to save OTP"})
	}

	_, errorOTP := otpCollection.InsertOne(context.TODO(), otp)

	if errorOTP != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Faield To Send OTP"})
	}
	sendEmailOTP(req.Email, code)
	fmt.Printf("OTP for %s: %s \n", req.PhoneNumber, code)
	c.JSON(http.StatusOK, gin.H{
		"phone_number": req.PhoneNumber,
		"code":         code,
		"message":      "OTP sent Success",
	})
}

func generateOTP() string {
	max := big.NewInt(999999)
	n, _ := rand.Int(rand.Reader, max)
	return fmt.Sprintf("%06d", n.Int64())
}

func verifyOTP(c *gin.Context) {
	var req VerifyOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	otpCollection := db.Collection("otps")
	var otp OTP
	err := otpCollection.FindOne(context.TODO(), bson.M{
		"phone_number": req.PhoneNumber,
		"code":         req.Code,
		"expires_at":   bson.M{"$gt": time.Now()},
	}).Decode(&otp)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid or expried OTP"})
		return
	}

	otpCollection.DeleteOne(context.TODO(), bson.M{"_id": otp.ID})

	userCollection := db.Collection("users")
	var user User
	err = userCollection.FindOne(context.TODO(), bson.M{"phone_number": req.PhoneNumber}).Decode(&user)

	if err == mongo.ErrNoDocuments {
		user = User{
			PhoneNumber: req.PhoneNumber,
			Role:        "user",
			CreatedAt:   time.Now(),
		}
		count, _ := userCollection.CountDocuments(context.TODO(), bson.M{})
		if count == 0 {
			user.Role = "admin"
		}

		result, err := userCollection.InsertOne(context.TODO(), user)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
			return
		}
		user.ID = result.InsertedID.(bson.ObjectID)
	}

	token, errJWT := generateJWT(user)
	if errJWT != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, AuthResponse{
		Token: token,
		User:  user,
	})

}

func generateJWT(user User) (string, error) {
	claims := JWTClaims{
		UserID:      user.ID.Hex(),
		PhoneNumber: user.PhoneNumber,
		Role:        user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tValue, err := token.SignedString(jwtSecret)
	return tValue, err
}

func authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(t *jwt.Token) (any, error) {
			return jwtSecret, nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		claims := token.Claims.(*JWTClaims)
		c.Set("user_id", claims.UserID)
		c.Set("phone_number", claims.PhoneNumber)
		c.Set("role", claims.Role)

		c.Next()
	}
}

func adminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists || role.(string) != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Admin access required"})
			c.Abort()
			return
		}
		c.Next()
	}
}

func userRoute(c *gin.Context) {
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

func adminRoute(c *gin.Context) {
	userID, _ := c.Get("user_id")
	phoneNumber, _ := c.Get("phone_number")

	userCollection := db.Collection("users")
	count, _ := userCollection.CountDocuments(context.TODO(), bson.M{})

	c.JSON(http.StatusOK, gin.H{
		"message":     "This os admin route - admin role required!",
		"admin_id":    userID,
		"admin_phone": phoneNumber,
		"total_user":  count,
		"time":        time.Now(),
	})
}

func sendEmailOTP(email, code string) error {
	if emailConfig.Username == "" || emailConfig.Password == "" {
		return fmt.Errorf("email configuration not set")
	}

	subject := "Your OTP Code"
	body := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Your OTP Code</title>
</head>
<body style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto; padding: 20px;">
    <div style="background-color: #f8f9fa; padding: 30px; border-radius: 10px; text-align: center;">
        <h1 style="color: #333; margin-bottom: 20px;">Your Verification Code</h1>
        <div style="background-color: #007bff; color: white; padding: 20px; border-radius: 5px; margin: 20px 0;">
            <h2 style="margin: 0; font-size: 32px; letter-spacing: 5px;">%s</h2>
        </div>
        <p style="color: #666; margin-top: 20px;">This code will expire in 5 minutes.</p>
        <p style="color: #666; font-size: 14px;">If you didn't request this code, please ignore this email.</p>
    </div>
</body>
</html>
`, code)

	mime := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n\n"
	msg := fmt.Sprintf("To: %s\r\nSubject: %s\r\n%s\r\n%s", email, subject, mime, body)
	auth := smtp.PlainAuth("", emailConfig.Username, emailConfig.Password, emailConfig.Host)
	err := smtp.SendMail(
		emailConfig.Host+":"+emailConfig.Port,
		auth,
		emailConfig.Username,
		[]string{email},
		[]byte(msg),
	)

	if err != nil {
		return fmt.Errorf("failed to send email: %v", err)
	}
	log.Printf("Email OTP sent successfully to %s", email)
	return nil
}

func publicRoute(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "This is public route - no authentication required!",
		"time":    time.Now(),
	})
}
