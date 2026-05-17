package cache

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"time"

	"influxql-proxy/config"

	"github.com/redis/go-redis/v9"
)

type CacheService interface {
	Get(ctx context.Context, key string) (string, bool)
	Set(ctx context.Context, key string, value string) error
	GenerateQueryKey(tenantID string, query string) string
}

type RedisCache struct {
	client *redis.Client
	ttl    time.Duration
	enabled bool
}

func NewRedisCache(cfg *config.Config) (*RedisCache, error) {
	if !cfg.CacheEnabled {
		log.Println("Cache is disabled")
		return &RedisCache{enabled: false}, nil
	}

	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort),
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		log.Printf("Warning: Failed to connect to Redis: %v, using mock cache", err)
		return &RedisCache{enabled: false}, nil
	}

	log.Println("Redis cache connected successfully")
	return &RedisCache{
		client:  client,
		ttl:     time.Duration(cfg.CacheTTLSeconds) * time.Second,
		enabled: true,
	}, nil
}

func (r *RedisCache) Get(ctx context.Context, key string) (string, bool) {
	if !r.enabled {
		return "", false
	}

	val, err := r.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", false
	}
	if err != nil {
		log.Printf("Cache get error: %v", err)
		return "", false
	}

	return val, true
}

func (r *RedisCache) Set(ctx context.Context, key string, value string) error {
	if !r.enabled {
		return nil
	}

	return r.client.Set(ctx, key, value, r.ttl).Err()
}

func (r *RedisCache) GenerateQueryKey(tenantID string, query string) string {
	hasher := sha256.New()
	hasher.Write([]byte(tenantID + ":" + query))
	hash := hex.EncodeToString(hasher.Sum(nil))
	return fmt.Sprintf("query:%s", hash)
}

type MockCache struct {
	data map[string]cacheItem
	ttl  time.Duration
}

type cacheItem struct {
	value     string
	expiresAt time.Time
}

func NewMockCache(ttlSeconds int) *MockCache {
	return &MockCache{
		data: make(map[string]cacheItem),
		ttl:  time.Duration(ttlSeconds) * time.Second,
	}
}

func (m *MockCache) Get(ctx context.Context, key string) (string, bool) {
	item, exists := m.data[key]
	if !exists {
		return "", false
	}

	if time.Now().After(item.expiresAt) {
		delete(m.data, key)
		return "", false
	}

	return item.value, true
}

func (m *MockCache) Set(ctx context.Context, key string, value string) error {
	m.data[key] = cacheItem{
		value:     value,
		expiresAt: time.Now().Add(m.ttl),
	}
	return nil
}

func (m *MockCache) GenerateQueryKey(tenantID string, query string) string {
	hasher := sha256.New()
	hasher.Write([]byte(tenantID + ":" + query))
	hash := hex.EncodeToString(hasher.Sum(nil))
	return fmt.Sprintf("query:%s", hash)
}
