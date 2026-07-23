package cache

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-redis/redis/v7"

	"go-clean-api-boilerplate/config"
)

var redisClient *redis.Client

type OTPConsumeResult int64

const (
	OTPMissing OTPConsumeResult = iota
	OTPUsed
	OTPInvalid
	OTPConsumed
)

// consumeOTPScript validates an OTP and marks it as used in one Redis command.
// SET KEEPTTL preserves the original expiry instead of extending the OTP lifetime.
var consumeOTPScript = redis.NewScript(`
local raw = redis.call("GET", KEYS[1])
if not raw then
  return 0
end

local otp = cjson.decode(raw)
if otp["Used"] then
  return 1
end

if otp["Value"] ~= ARGV[1] then
  return 2
end

otp["Used"] = true
redis.call("SET", KEYS[1], cjson.encode(otp), "KEEPTTL")
return 3
`)

func InitRedis(cfg *config.Config) error {
	redisClient = redis.NewClient(&redis.Options{
		Addr:               fmt.Sprintf("%s:%s", cfg.Redis.Host, cfg.Redis.Port),
		Password:           cfg.Redis.Password,
		DB:                 0,
		DialTimeout:        cfg.Redis.DialTimeout * time.Second,
		ReadTimeout:        cfg.Redis.ReadTimeout * time.Second,
		WriteTimeout:       cfg.Redis.WriteTimeout * time.Second,
		PoolSize:           cfg.Redis.PoolSize,
		PoolTimeout:        cfg.Redis.PoolTimeout,
		IdleTimeout:        500 * time.Millisecond,
		IdleCheckFrequency: cfg.Redis.IdleCheckFrequency * time.Millisecond,
	})

	_, err := redisClient.Ping().Result()
	if err != nil {
		return err
	}
	return nil
}

func GetRedis() *redis.Client {
	return redisClient
}

func CloseRedis() {
	redisClient.Close()
}

func Set[T any](c *redis.Client, key string, value T, duration time.Duration) error {
	v, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.Set(key, v, duration).Err()
}

func Get[T any](c *redis.Client, key string) (T, error) {
	var dest T = *new(T)
	v, err := c.Get(key).Result()
	if err != nil {
		return dest, err
	}
	err = json.Unmarshal([]byte(v), &dest)
	if err != nil {
		return dest, err
	}
	return dest, nil
}

// ConsumeOTP atomically verifies expectedOTP and prevents it from being used
// again. The stored JSON value must contain Value and Used fields.
func ConsumeOTP(c *redis.Client, key string, expectedOTP string) (OTPConsumeResult, error) {
	result, err := consumeOTPScript.Run(c, []string{key}, expectedOTP).Result()
	if err != nil {
		return OTPMissing, err
	}

	status, ok := result.(int64)
	if !ok {
		return OTPMissing, fmt.Errorf("unexpected OTP consume result type %T", result)
	}
	return OTPConsumeResult(status), nil
}
