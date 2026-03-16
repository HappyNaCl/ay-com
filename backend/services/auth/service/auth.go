package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/HappyNaCl/tpa-web/backend/services/auth/factory"
	"github.com/HappyNaCl/tpa-web/backend/services/auth/model"
	"github.com/HappyNaCl/tpa-web/backend/services/auth/types"
	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/auth"
	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/supabase"
	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/users"
	"github.com/golang-jwt/jwt"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc"
	"gorm.io/gorm"
)

type AuthService struct {
	redis        *redis.Client
	db           *gorm.DB
	userGRPC     *grpc.ClientConn
	supabaseGRPC *grpc.ClientConn
	rabbitCh     *amqp.Channel
}

// BanUser implements types.AuthService.
func (as *AuthService) BanUser(ctx context.Context, email string) error {
	if err := as.db.Model(&model.UserCredential{}).
		Where("email = ?", email).
		Update("is_banned", true).Error; err != nil {
			return err
	}

	return nil
}

// GetAllCredential implements types.AuthService.
func (as *AuthService) GetAllCredential(ctx context.Context) ([]*model.UserCredential, error) {
	var credentials []*model.UserCredential
	if err := as.db.Find(&credentials).Error; err != nil {
		return nil, err
	}

	if len(credentials) == 0 {
		return nil, errors.New("no credentials found")
	}

	return credentials, nil
}

// UnbanUser implements types.AuthService.
func (as *AuthService) UnbanUser(ctx context.Context, email string) error {
	if err := as.db.Model(&model.UserCredential{}).
		Where("email = ?", email).
		Update("is_banned", false).Error; err != nil {
			return err
	}

	return nil
}

func NewAuthService(db *gorm.DB, redis *redis.Client, uc *grpc.ClientConn, sc *grpc.ClientConn, rabbitCh *amqp.Channel) types.AuthService {
	return &AuthService{
		redis:        redis,
		db:           db,
		userGRPC:     uc,
		supabaseGRPC: sc,
		rabbitCh:     rabbitCh,
	}
}

var (
	ErrDuplicateEmail      = errors.New("email already being used")
	ErrDuplicateUsername   = errors.New("username already being used")
	ErrUserNotFound        = errors.New("user not found")
	ErrUserDeactivated     = errors.New("user deactivated")
	ErrUserBanned          = errors.New("user banned")
	ErrHashMismatch        = errors.New("invalid credentials")
	ErrTokenNotFound       = errors.New("token not found")
	ErrExpiredRefreshToken = errors.New("refresh token expired")
	ErrWrongSecurityAnswer = errors.New("wrong security answer")
	ErrSamePassword        = errors.New("this is the same password as the old one")
)

func (as *AuthService) Register(ctx context.Context, req *auth.RegisterRequest) (bool, error) {
	res, err := as.isEmailUnique(req.GetEmail())
	if err != nil || !res {
		return false, err
	}

	err = as.isUsernameUnique(req.GetUsername())
	if err != nil {
		return false, err
	}

	res, err = as.createUser(req)
	if err != nil {
		return false, err
	}

	return res, nil
}

func (as *AuthService) Login(ctx context.Context, email, password string) (string, string, error) {
	var user model.UserCredential
	result := as.db.Where("email = ?", email).First(&user)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return "", "", ErrUserNotFound
	}

	if result.Error != nil {
		return "", "", result.Error
	}

	if user.IsDeactivated {
		return "", "", ErrUserDeactivated
	}

	if user.IsBanned {
		return "", "", ErrUserBanned
	}

	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", "", ErrHashMismatch
	}

	refreshToken, err := as.saveRefreshToken(email)
	if err != nil {
		return "", "", err
	}

	jwtToken, err := as.getJwt(email)
	if err != nil {
		return "", "", err
	}

	return refreshToken, jwtToken, nil
}

func (as *AuthService) Refresh(ctx context.Context, refreshToken string) (string, string, error) {
	var token model.RefreshToken
	result := as.db.Where("refresh_token = ?", refreshToken).First(&token)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return "", "", ErrTokenNotFound
	}

	if result.Error != nil {
		return "", "", result.Error
	}

	if time.Now().After(token.ExpiresAt) {
		return "", "", ErrExpiredRefreshToken
	}

	jwtToken, err := as.getJwt(token.Email)
	if err != nil {
		return "", "", err
	}

	err = as.deleteRefreshToken(token.Email)
	if err != nil {
		return "", "", err
	}

	newToken, err := as.saveRefreshToken(token.Email)
	if err != nil {
		return "", "", err
	}

	return newToken, jwtToken, nil
}

func (as *AuthService) createUser(req *auth.RegisterRequest) (bool, error) {
	userClient := users.NewUserServiceClient(as.userGRPC)
	supabaseClient := supabase.NewSupabaseServiceClient(as.supabaseGRPC)

	factory := factory.NewCredentialFactory()

	cred, err := factory.GetCredential(req.GetEmail(), req.GetPassword(), req.GetAnswer(), int(req.GetQuestionId()))

	if err != nil {
		zap.L().Sugar().Errorf("Failed to hash")
		return false, err
	}

	res := as.db.Create(cred)

	if res.Error != nil {
		return false, err
	}
	zap.L().Sugar().Infof("Credential saved to Credential Table")

	var avatarUrl = "https://placehold.co/600x400"
	var bannerUrl = "https://placehold.co/1600x400"

	sctx, scancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer scancel()

	if req.GetAvatar() != nil {
		// Upload Avatar Image
		avatarRes, err := supabaseClient.UploadImage(sctx, &supabase.UploadImageRequest{
			FileData:    req.GetAvatar(),
			FileName:    fmt.Sprintf("avatar%s", req.GetAvatarExtension()),
			FolderPath:  fmt.Sprintf("profile/%s", req.GetEmail()),
			ContentType: req.GetAvatarContentType(),
		})

		if err != nil {
			as.db.Delete(cred)
			return false, err
		}

		avatarUrl = avatarRes.GetPublicUrl()
	}

	if req.GetBanner() != nil {
		// Upload Banner Image
		bannerRes, err := supabaseClient.UploadImage(sctx, &supabase.UploadImageRequest{
			FileData:    req.GetBanner(),
			FileName:    fmt.Sprintf("banner%s", req.GetBannerExtension()),
			FolderPath:  fmt.Sprintf("profile/%s", req.GetEmail()),
			ContentType: req.GetBannerContentType(),
		})

		if err != nil {
			as.db.Delete(cred)
			return false, err
		}

		bannerUrl = bannerRes.GetPublicUrl()
	}

	uctx, ucancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer ucancel()

	_, err = userClient.CreateUser(uctx, &users.CreateUserRequest{
		Name:        req.GetName(),
		Email:       req.GetEmail(),
		Username:    req.GetUsername(),
		DateOfBirth: req.GetDateOfBirth(),
		Gender:      req.GetGender(),
		AvatarUrl:   avatarUrl,
		BannerUrl:   bannerUrl,
	})

	if err != nil {
		return false, err
	}

	registerMessage := types.UserRegistrationMessage{
		Email:    req.GetEmail(),
		Username: req.GetUsername(),
	}

	jsonMessage, err := json.Marshal(registerMessage)
	if err != nil {
		return false, err
	}

	err = as.rabbitCh.Publish(
		"user_registration_exchange",
		"",
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        []byte(jsonMessage),
		},
	)

	if err != nil {
		zap.L().Sugar().Errorf("Failed to publish message to RabbitMQ: %v", err)
		return false, err
	}

	return true, err
}

func (as *AuthService) IsEmailExist(ctx context.Context, email string) (bool, error) {
	exists, err := as.redis.Exists(context.Background(), "used-email:"+email).Result()
	if err != nil {
		return false, err
	}

	if exists > 0 {
		zap.L().Sugar().Infof("Email cache hit")
		return true, nil
	}

	var user model.UserCredential
	result := as.db.Select("email").Where("email = ?", email).First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return false, nil
	}

	if result.Error != nil {
		return false, result.Error
	}

	err = as.redis.Set(context.Background(), "used-email:"+user.Email, true, 24*time.Hour).Err()
	if err != nil {
		return false, err
	}

	if user.IsBanned {
		return false, ErrUserBanned
	}

	if user.IsDeactivated {
		return false, ErrUserDeactivated
	}

	return true, nil
}

func (as *AuthService) VerifyAnswer(ctx context.Context, email string, answer string) (bool, error) {
	var question model.UserCredential
	result := as.db.Where("email = ?", email).First(&question)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return false, ErrUserNotFound
	}

	if result.Error != nil {
		return false, result.Error
	}

	if strings.EqualFold(question.Answer, answer) {
		return true, nil
	}

	return false, ErrWrongSecurityAnswer
}

func (as *AuthService) ChangePassword(ctx context.Context, email string, password string, answer string) error {
	var user model.UserCredential
	result := as.db.Where("email = ?", email).First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return ErrUserNotFound
	}

	if result.Error != nil {
		return result.Error
	}

	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)) == nil {
		return ErrSamePassword
	}

	if !strings.EqualFold(user.Answer, answer) {
		return ErrWrongSecurityAnswer
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.Password = string(hashedPassword)
	res := as.db.Save(&user)

	if res.Error != nil {
		return res.Error
	}

	return nil
}

func (as *AuthService) Logout(ctx context.Context, email string) error {
	res := as.db.Delete(&model.RefreshToken{}, "email = ?", email)

	if errors.Is(res.Error, gorm.ErrRecordNotFound) {
		return ErrTokenNotFound
	}

	if res.Error != nil {
		return res.Error
	}

	return nil
}

func (as *AuthService) isEmailUnique(email string) (bool, error) {
	exists, err := as.redis.Exists(context.Background(), "used-email:"+email).Result()
	if err != nil {
		return false, err
	}

	if exists > 0 {
		zap.L().Sugar().Infof("Email cache hit")
		return false, errors.New("email already being used")
	}

	var user model.UserCredential
	result := as.db.Select("email").Where("email = ?", email).First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return true, nil
	}

	if result.Error != nil {
		return false, result.Error
	}

	err = as.redis.Set(context.Background(), "used-email:"+user.Email, true, 24*time.Hour).Err()
	if err != nil {
		return false, err
	}
	return false, nil
}

func (as *AuthService) isUsernameUnique(username string) error {
	userClient := users.NewUserServiceClient(as.userGRPC)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)

	defer cancel()

	res, err := userClient.IsUsernameUnique(ctx, &users.IsUsernameUniqueRequest{
		Username: username,
	})

	if err != nil {
		return err
	}

	if !res.IsUnique {
		return ErrDuplicateUsername
	}

	return nil
}

func generateSecureToken(nBytes int) (string, error) {
	bytes := make([]byte, nBytes)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func (as *AuthService) saveRefreshToken(email string) (string, error) {
	refreshToken, err := generateSecureToken(32)
	if err != nil {
		return "", err
	}

	var existing model.RefreshToken
	if err := as.db.Where("email = ?", email).First(&existing).Error; err == nil {
		existing.RefreshToken = refreshToken
		existing.ExpiresAt = time.Now().Add(7 * 24 * time.Hour)
		if err := as.db.Save(&existing).Error; err != nil {
			return "", err
		}
	} else if errors.Is(err, gorm.ErrRecordNotFound) {
		newToken := model.RefreshToken{
			Email:        email,
			RefreshToken: refreshToken,
			ExpiresAt:    time.Now().Add(7 * 24 * time.Hour),
		}
		if err := as.db.Create(&newToken).Error; err != nil {
			return "", err
		}
	} else {
		return "", err
	}

	zap.L().Sugar().Infof("Refresh Token for %s issued", email)

	return refreshToken, nil
}

func (as *AuthService) deleteRefreshToken(email string) error {
	res := as.db.Delete(&model.RefreshToken{}, "email = ?", email)
	return res.Error
}

func (as *AuthService) getJwt(email string) (string, error) {
	userClient := users.NewUserServiceClient(as.userGRPC)

	res, err := userClient.GetJwtInfo(context.Background(), &users.GetJwtInfoRequest{
		Email: email,
	})

	if err != nil {
		return "", err
	}

	claims := jwt.MapClaims{
		"sub":      res.Id,
		"iat":      time.Now().Unix(),
		"exp":      time.Now().Add(1 * time.Hour).Unix(),
		"username": res.Username,
		"role":     res.Role,
		"email":    email,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	jwtSecret := os.Getenv("JWT_SECRET")
	byteSecret := []byte(jwtSecret)
	return token.SignedString(byteSecret)
}

func (as *AuthService) UpdatePassword(ctx context.Context, email, currentPassword, newPassword string) error {
	var user model.UserCredential
	result := as.db.Where("email = ?", email).First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return ErrUserNotFound
	}

	if result.Error != nil {
		return result.Error
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(currentPassword)); err != nil {
		return ErrHashMismatch
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.Password = string(hashedPassword)
	res := as.db.Save(&user)

	if res.Error != nil {
		return res.Error
	}

	return nil
}

func (as *AuthService) DeactivateAccount(ctx context.Context, email string) error {
	var user model.UserCredential
	result := as.db.Where("email = ?", email).First(&user)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return ErrUserNotFound
	}

	if result.Error != nil {
		return result.Error
	}

	user.IsDeactivated = true
	res := as.db.Save(&user)

	if res.Error != nil {
		return res.Error
	}

	return nil
}
