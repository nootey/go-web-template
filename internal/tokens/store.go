package tokens

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"go-web-template/config"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// Purposes namespace tokens so a confirm token can never be consumed as a reset
// token (and vice versa).
const (
	PurposeConfirm = "confirm"
	PurposeReset   = "reset"
)

var ErrNotFound = errors.New("token not found")

type TokenStoreInterface interface {
	Create(ctx context.Context, purpose string, userID int64, ttl time.Duration) (string, error)
	Consume(ctx context.Context, purpose, id string) (int64, error)
}

type Store struct {
	rdb *redis.Client
	cfg config.TokenConfig
}

var _ TokenStoreInterface = (*Store)(nil)

func NewStore(rdb *redis.Client, cfg config.TokenConfig) *Store {
	return &Store{rdb: rdb, cfg: cfg}
}

func (s *Store) Create(ctx context.Context, purpose string, userID int64, ttl time.Duration) (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("failed to generate token id: %w", err)
	}
	id := base64.RawURLEncoding.EncodeToString(buf)

	pipe := s.rdb.TxPipeline()
	pipe.HSet(ctx, key(purpose, id), map[string]any{
		"user_id":    userID,
		"created_at": time.Now().Unix(),
	})
	pipe.Expire(ctx, key(purpose, id), ttl)
	// Index by user so using one token can cancel the others.
	pipe.SAdd(ctx, userKey(purpose, userID), id)
	pipe.ExpireNX(ctx, userKey(purpose, userID), ttl)
	pipe.ExpireGT(ctx, userKey(purpose, userID), ttl)
	if _, err := pipe.Exec(ctx); err != nil {
		return "", fmt.Errorf("failed to store token: %w", err)
	}

	return id, nil
}

// Consume deletes the token after reading it, so each token works exactly once.
// It also deletes the user's other tokens with the same purpose.
func (s *Store) Consume(ctx context.Context, purpose, id string) (int64, error) {
	val, err := s.rdb.HGet(ctx, key(purpose, id), "user_id").Result()
	if errors.Is(err, redis.Nil) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("failed to read token: %w", err)
	}

	userID, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("failed to parse token user id: %w", err)
	}

	ids, err := s.rdb.SMembers(ctx, userKey(purpose, userID)).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to read user tokens: %w", err)
	}

	pipe := s.rdb.TxPipeline()
	pipe.Del(ctx, key(purpose, id))
	for _, other := range ids {
		pipe.Del(ctx, key(purpose, other))
		// Not a Del of the index, which would lose a token created since the read.
		pipe.SRem(ctx, userKey(purpose, userID), other)
	}
	if _, err := pipe.Exec(ctx); err != nil {
		return 0, fmt.Errorf("failed to delete tokens: %w", err)
	}

	return userID, nil
}

func key(purpose, id string) string {
	return "token:" + purpose + ":" + id
}

func userKey(purpose string, userID int64) string {
	return "user:tokens:" + purpose + ":" + strconv.FormatInt(userID, 10)
}
