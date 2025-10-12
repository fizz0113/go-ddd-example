package redis

import (
	"context"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type AuthRepository struct {
	ctx         context.Context
	redisClient *redis.Client
}

func NewAuthRepository(ctx context.Context, redisClient *redis.Client) *AuthRepository {
	return &AuthRepository{
		ctx:         ctx,
		redisClient: redisClient,
	}
}

func (x *AuthRepository) SetRefreshToken(token string, allow bool, expiration time.Duration) error {
	return x.redisClient.Set(x.ctx, "auth:refresh_token:"+token, allow, expiration).Err()
}

func (x *AuthRepository) GetRefreshToken(token string) (bool, error) {
	allowStr, err := x.redisClient.Get(x.ctx, "auth:refresh_token:"+token).Result()
	if err != nil {
		return false, err
	}
	return strconv.ParseBool(allowStr)
}

func (x *AuthRepository) DelRefreshToken(token string) error {
	return x.redisClient.Del(x.ctx, "auth:refresh_token:"+token).Err()
}

func (x *AuthRepository) SetAccessToken(token string, userID uint, expiration time.Duration) error {
	return x.redisClient.Set(x.ctx, "auth:access_token:"+token, userID, expiration).Err()
}

func (x *AuthRepository) GetAccessToken(token string) (uint, error) {
	userIDStr, err := x.redisClient.Get(x.ctx, "auth:access_token:"+token).Result()
	if err != nil {
		return 0, err
	}
	userIDUi64, err := strconv.ParseUint(userIDStr, 10, 32)
	return uint(userIDUi64), err
}

func (x *AuthRepository) DelAccessToken(token string) error {
	return x.redisClient.Del(x.ctx, "auth:access_token:"+token).Err()
}
