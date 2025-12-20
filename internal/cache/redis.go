package cache

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/go-redis/redis/v8"
)

// RedisCache implements ThoughtSignatureCache interface using Redis
type RedisCache struct {
	client    *redis.Client
	keyPrefix string
	defaultTTL time.Duration
	ctx       context.Context
}

// NewRedisCache creates a new Redis-based thought signature cache
func NewRedisCache() (*RedisCache, error) {
	// Get Redis configuration from environment
	redisAddr := os.Getenv("REDIS_ADDRESS")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	redisPassword := os.Getenv("REDIS_PASSWORD")
	redisDB := 0
	if dbStr := os.Getenv("REDIS_DB"); dbStr != "" {
		if _, err := fmt.Sscanf(dbStr, "%d", &redisDB); err != nil {
			log.Printf("Invalid REDIS_DB value, using default: %v", err)
		}
	}

	// Create Redis client
	rdb := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPassword,
		DB:       redisDB,
	})

	// Test connection
	ctx := context.Background()
	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	// Default TTL of 30 minutes
	ttl := 30 * time.Minute
	if ttlStr := os.Getenv("THOUGHT_SIGNATURE_TTL"); ttlStr != "" {
		if parsedTTL, err := time.ParseDuration(ttlStr); err == nil {
			ttl = parsedTTL
		}
	}

	keyPrefix := os.Getenv("REDIS_KEY_PREFIX")
	if keyPrefix == "" {
		keyPrefix = "thought_signature:"
	}

	log.Printf("Connected to Redis at %s, using DB %d", redisAddr, redisDB)

	return &RedisCache{
		client:    rdb,
		keyPrefix: keyPrefix,
		defaultTTL: ttl,
		ctx:       ctx,
	}, nil
}

// GenerateKey creates a cache key for a function call
func (r *RedisCache) GenerateKey(model string, functionName string, args map[string]interface{}) string {
	// Create a consistent key based on model, function name, and args
	data := map[string]interface{}{
		"model": model,
		"name":  functionName,
		"args":  args,
	}

	jsonBytes, _ := json.Marshal(data)
	hash := md5.Sum(jsonBytes)
	return r.keyPrefix + hex.EncodeToString(hash[:])
}

// Store stores a thought signature for a function call
func (r *RedisCache) Store(key, thoughtSignature string) {
	err := r.client.Set(r.ctx, key, thoughtSignature, r.defaultTTL).Err()
	if err != nil {
		log.Printf("Failed to store thought_signature in Redis: %v", err)
	} else {
		log.Printf("Stored thought_signature for key %s (expires in %v)", key, r.defaultTTL)
	}
}

// Get retrieves a thought signature from cache
func (r *RedisCache) Get(key string) (string, bool) {
	val, err := r.client.Get(r.ctx, key).Result()
	if err == redis.Nil {
		return "", false
	}
	if err != nil {
		log.Printf("Failed to get thought_signature from Redis: %v", err)
		return "", false
	}

	log.Printf("Retrieved thought_signature for key %s", key)
	return val, true
}

// Close closes the Redis connection
func (r *RedisCache) Close() {
	if r.client != nil {
		r.client.Close()
	}
}

// GetStats returns cache statistics
func (r *RedisCache) GetStats() map[string]interface{} {
	info, err := r.client.Info(r.ctx, "memory").Result()
	if err != nil {
		return map[string]interface{}{
			"error": err.Error(),
		}
	}

	return map[string]interface{}{
		"type":      "redis",
		"ttl_minutes": r.defaultTTL.Minutes(),
		"info":      info,
	}
}

// HealthCheck verifies Redis connection is healthy
func (r *RedisCache) HealthCheck() error {
	_, err := r.client.Ping(r.ctx).Result()
	return err
}