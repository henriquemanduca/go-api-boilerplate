package usecase

import (
	"fmt"
	"time"

	"github.com/go-redis/redis/v7"

	"go-clean-api-boilerplate/common"
	"go-clean-api-boilerplate/config"
	constant "go-clean-api-boilerplate/constant"
	"go-clean-api-boilerplate/infra/cache"
	"go-clean-api-boilerplate/pkg/logging"
	"go-clean-api-boilerplate/pkg/service_errors"
)

type OtpUsecase struct {
	logger      logging.Logger
	cfg         *config.Config
	redisClient *redis.Client
}

type otpDto struct {
	Value string
	Used  bool
}

func NewOtpUsecase(cfg *config.Config) *OtpUsecase {
	logger := logging.NewLogger(cfg)
	redis := cache.GetRedis()
	return &OtpUsecase{logger: logger, cfg: cfg, redisClient: redis}
}

func (u *OtpUsecase) SendOtp(mobileNumber string) error {
	otp, err := common.GenerateOtp()
	if err != nil {
		return err
	}
	err = u.SetOtp(mobileNumber, otp)
	if err != nil {
		return err
	}
	return nil
}

func (u *OtpUsecase) SetOtp(mobileNumber string, otp string) error {
	key := fmt.Sprintf("%s:%s", constant.RedisOtpDefaultKey, mobileNumber)
	val := &otpDto{
		Value: otp,
		Used:  false,
	}

	res, err := cache.Get[otpDto](u.redisClient, key)
	if err == nil && !res.Used {
		return &service_errors.ServiceError{EndUserMessage: service_errors.OptExists}
	} else if err == nil && res.Used {
		return &service_errors.ServiceError{EndUserMessage: service_errors.OtpUsed}
	}
	err = cache.Set(u.redisClient, key, val, u.cfg.Otp.ExpireTime*time.Second)
	if err != nil {
		return err
	}
	return nil
}

func (u *OtpUsecase) ValidateOtp(mobileNumber string, otp string) error {
	key := fmt.Sprintf("%s:%s", constant.RedisOtpDefaultKey, mobileNumber)
	result, err := cache.ConsumeOTP(u.redisClient, key, otp)
	if err != nil {
		return err
	}

	switch result {
	case cache.OTPMissing, cache.OTPInvalid:
		return &service_errors.ServiceError{EndUserMessage: service_errors.OtpNotValid}
	case cache.OTPUsed:
		return &service_errors.ServiceError{EndUserMessage: service_errors.OtpUsed}
	case cache.OTPConsumed:
		return nil
	default:
		return fmt.Errorf("unexpected OTP consume result: %d", result)
	}
}
