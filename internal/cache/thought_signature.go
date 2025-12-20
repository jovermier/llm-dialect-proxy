package cache

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"
	"time"
)

// CacheType represents the type of cache backend
type CacheType string

const (
	CacheTypeNone   CacheType = "none"
	CacheTypeMemory CacheType = "memory"
	CacheTypeRedis  CacheType = "redis"
)

// ThoughtSignatureCache interface for different cache implementations
type ThoughtSignatureCache interface {
	GenerateKey(model string, functionName string, args map[string]interface{}) string
	Store(key, thoughtSignature string)
	Get(key string) (string, bool)
	GetStats() map[string]interface{}
}

// MemoryCache manages caching of thought_signatures for function calls in memory
type MemoryCache struct {
	cache       map[string]CacheEntry
	mutex       sync.RWMutex
	defaultTTL  time.Duration
	cleanupTick *time.Ticker
}

// CacheEntry represents a cached thought signature
type CacheEntry struct {
	ThoughtSignature string
	ExpiresAt       time.Time
}

// NewThoughtSignatureCache creates a new thought signature cache based on configuration
func NewThoughtSignatureCache() ThoughtSignatureCache {
	cacheType := CacheType(os.Getenv("THOUGHT_SIGNATURE_CACHE_TYPE"))
	if cacheType == "" {
		cacheType = CacheTypeMemory // Default to memory cache
	}

	switch cacheType {
	case CacheTypeNone:
		return &NoOpCache{}
	case CacheTypeMemory:
		return newMemoryCache()
	case CacheTypeRedis:
		return newRedisCache()
	default:
		log.Printf("Unknown cache type '%s', defaulting to memory cache", cacheType)
		return newMemoryCache()
	}
}

// newMemoryCache creates a new in-memory cache
func newMemoryCache() *MemoryCache {
	// Default TTL of 30 minutes - enough for a typical conversation
	ttl := 30 * time.Minute
	if ttlStr := os.Getenv("THOUGHT_SIGNATURE_TTL"); ttlStr != "" {
		if parsedTTL, err := time.ParseDuration(ttlStr); err == nil {
			ttl = parsedTTL
		}
	}

	cache := &MemoryCache{
		cache:      make(map[string]CacheEntry),
		defaultTTL: ttl,
	}

	// Start cleanup routine
	cache.cleanupTick = time.NewTicker(5 * time.Minute)
	go cache.cleanupExpired()

	log.Printf("Initialized memory cache with TTL %v", ttl)
	return cache
}

// newRedisCache creates a new Redis cache
func newRedisCache() ThoughtSignatureCache {
	redisCache, err := NewRedisCache()
	if err != nil {
		log.Printf("Failed to create Redis cache, falling back to memory cache: %v", err)
		return newMemoryCache()
	}
	return redisCache
}

// NoOpCache is a cache implementation that does nothing
type NoOpCache struct{}

func (c *NoOpCache) GenerateKey(model string, functionName string, args map[string]interface{}) string {
	// Generate key for consistency but don't use it
	data := map[string]interface{}{
		"model": model,
		"name":  functionName,
		"args":  args,
	}
	jsonBytes, _ := json.Marshal(data)
	hash := md5.Sum(jsonBytes)
	return hex.EncodeToString(hash[:])
}

func (c *NoOpCache) Store(key, thoughtSignature string) {
	// Do nothing
}

func (c *NoOpCache) Get(key string) (string, bool) {
	// Always return not found
	return "", false
}

func (c *NoOpCache) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"type": "noop",
	}
}

// GenerateKey creates a cache key for a function call
func (c *MemoryCache) GenerateKey(model string, functionName string, args map[string]interface{}) string {
	// Create a consistent key based on model, function name, and args
	data := map[string]interface{}{
		"model":   model,
		"name":    functionName,
		"args":    args,
	}

	jsonBytes, _ := json.Marshal(data)
	hash := md5.Sum(jsonBytes)
	return hex.EncodeToString(hash[:])
}

// Store stores a thought signature for a function call
func (c *MemoryCache) Store(key, thoughtSignature string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.cache[key] = CacheEntry{
		ThoughtSignature: thoughtSignature,
		ExpiresAt:       time.Now().Add(c.defaultTTL),
	}

	log.Printf("Stored thought_signature for key %s (expires in %v)", key, c.defaultTTL)
}

// Get retrieves a thought signature from cache
func (c *MemoryCache) Get(key string) (string, bool) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	entry, exists := c.cache[key]
	if !exists {
		return "", false
	}

	// Check if expired
	if time.Now().After(entry.ExpiresAt) {
		// Expired entry, will be cleaned up by background routine
		return "", false
	}

	log.Printf("Retrieved thought_signature for key %s", key)
	return entry.ThoughtSignature, true
}

// ExtractConversationKey extracts a conversation identifier from messages
// This helps maintain the same thought_signature across a conversation
func (c *MemoryCache) ExtractConversationKey(messages []map[string]interface{}) string {
	// Look for recent assistant messages with function calls to extract conversation context
	for i := len(messages) - 1; i >= 0 && i >= len(messages)-5; i-- {
		msg := messages[i]
		if role, ok := msg["role"].(string); ok && role == "assistant" {
			// Check for function calls in the message
			if content, ok := msg["content"].([]interface{}); ok {
				for _, item := range content {
					if itemMap, ok := item.(map[string]interface{}); ok {
						if itemType, ok := itemMap["type"].(string); ok && itemType == "tool_use" {
							// Found a function call, use it as conversation context
							if name, ok := itemMap["name"].(string); ok {
								return fmt.Sprintf("conv:%s", name)
							}
						}
					}
				}
			}
		}
	}

	return ""
}

// cleanupExpired removes expired entries from the cache
func (c *MemoryCache) cleanupExpired() {
	for range c.cleanupTick.C {
		c.mutex.Lock()
		now := time.Now()

		for key, entry := range c.cache {
			if now.After(entry.ExpiresAt) {
				delete(c.cache, key)
			}
		}

		c.mutex.Unlock()
	}
}

// Close stops the cleanup routine
func (c *MemoryCache) Close() {
	if c.cleanupTick != nil {
		c.cleanupTick.Stop()
	}
}

// GetStats returns cache statistics
func (c *MemoryCache) GetStats() map[string]interface{} {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	total := len(c.cache)
	expired := 0
	now := time.Now()

	for _, entry := range c.cache {
		if now.After(entry.ExpiresAt) {
			expired++
		}
	}

	return map[string]interface{}{
		"total_entries": total,
		"expired_entries": expired,
		"active_entries": total - expired,
		"ttl_minutes": c.defaultTTL.Minutes(),
	}
}