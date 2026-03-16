package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/HappyNaCl/tpa-web/backend/services/auth/types"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type OTPService struct {
	redis *redis.Client
	rabbitCh *amqp.Channel
}

func NewOTPService(redis *redis.Client, rabbitCh *amqp.Channel) types.OTPService{
	return &OTPService{
		redis: redis,
		rabbitCh: rabbitCh,
	}
}

var (
	ErrOTPNotFound = errors.New("otp not found")
	ErrOTPCooldown = errors.New("please wait 1 minute before requesting a new otp")
	ErrOTPMismatch = errors.New("otp mismatch")
)

func (os *OTPService) CreateOTP(ctx context.Context, email string) error {
	key := fmt.Sprintf("otp:%s", email)

	ttl, err := os.redis.TTL(ctx, key).Result()
	if err != nil {
		return err
	}

	if ttl > 0 {
		if ttl > 4*time.Minute {
			return ErrOTPCooldown
		}
	}

	otpCode := fmt.Sprintf("%06d", rand.Intn(1000000))
	zap.L().Sugar().Infof("OTP Code for %s is %s", email, otpCode)
	err = os.redis.Set(ctx, key, otpCode, 5*time.Minute).Err()
	if err != nil {
		return err
	}

	verificationMessage := types.UserVerificationMessage{
		Email: email,
		OTP: otpCode,
	}

	jsonMessage, err := json.Marshal(verificationMessage)
	if err != nil {
		return err
	}

	os.rabbitCh.Publish(
		"",
		"user_verification",
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body: []byte(jsonMessage),
		},
	)
	return nil
}

func (os *OTPService) VerifyOTP(ctx context.Context, otp, email string) (bool, error) {
	key := fmt.Sprintf("otp:%s", email)
	otpCode, err := os.redis.Get(ctx, key).Result()

	zap.L().Sugar().Infof("OTP Code from user %s, OTP from redis %s", otp, otpCode)
	if redis.Nil == err {
		return false, ErrOTPNotFound
	}

	if err != nil {
		return false, err
	}

	if otpCode != otp {
		return false, ErrOTPMismatch
	}

	res := os.redis.Del(ctx, key)
	if res.Err() != nil {
		return false, res.Err()
	}

	return true, nil
}