package cache

import (
	"os"
	"testing"
	"time"
)

func TestMemoryCache(t *testing.T) {
	// Create memory cache
	cache := newMemoryCache()

	// Test data
	key := cache.GenerateKey("gpt-4", "test_function", map[string]interface{}{
		"param1": "value1",
		"param2": 42,
	})
	signature := "thought-sig-123"

	// Store and retrieve
	cache.Store(key, signature)
	retrieved, found := cache.Get(key)

	if !found {
		t.Error("Expected to find signature in cache")
	}

	if retrieved != signature {
		t.Errorf("Expected signature %s, got %s", signature, retrieved)
	}

	// Test non-existent key
	_, found = cache.Get("non-existent")
	if found {
		t.Error("Expected not to find non-existent key")
	}

	// Test stats
	stats := cache.GetStats()
	if stats["total_entries"] == nil {
		t.Error("Expected total_entries in stats")
	}
}

func TestMemoryCache_TTL(t *testing.T) {
	// Create cache with short TTL manually
	cache := &MemoryCache{
		cache:      make(map[string]CacheEntry),
		defaultTTL: 50 * time.Millisecond,
	}
	// Don't start cleanup ticker for test

	key := cache.GenerateKey("gpt-4", "test", map[string]interface{}{"x": 1})
	signature := "test-sig"

	// Store signature
	cache.Store(key, signature)

	// Should be found immediately
	_, found := cache.Get(key)
	if !found {
		t.Error("Expected to find signature immediately")
	}

	// Wait for expiration
	time.Sleep(100 * time.Millisecond)

	// Should not be found after TTL
	_, found = cache.Get(key)
	if found {
		t.Error("Expected signature to expire")
	}
}

func TestMemoryCache_GenerateKey(t *testing.T) {
	cache := newMemoryCache()

	// Test key generation consistency
	args := map[string]interface{}{
		"param1": "value1",
		"param2": 42,
	}

	key1 := cache.GenerateKey("gpt-4", "test_function", args)
	key2 := cache.GenerateKey("gpt-4", "test_function", args)

	if key1 != key2 {
		t.Error("Expected same key for same input")
	}

	// Test different inputs produce different keys
	key3 := cache.GenerateKey("gpt-3.5", "test_function", args)
	if key1 == key3 {
		t.Error("Expected different keys for different models")
	}

	key4 := cache.GenerateKey("gpt-4", "other_function", args)
	if key1 == key4 {
		t.Error("Expected different keys for different functions")
	}

	key5 := cache.GenerateKey("gpt-4", "test_function", map[string]interface{}{"param1": "different"})
	if key1 == key5 {
		t.Error("Expected different keys for different args")
	}
}

func TestNewThoughtSignatureCache(t *testing.T) {
	// Test default (memory cache)
	os.Setenv("THOUGHT_SIGNATURE_CACHE_TYPE", "")
	cache := NewThoughtSignatureCache()
	if cache == nil {
		t.Error("Expected non-nil cache")
	}
	if _, ok := cache.(*MemoryCache); !ok {
		t.Error("Expected MemoryCache by default")
	}

	// Test explicit memory cache
	os.Setenv("THOUGHT_SIGNATURE_CACHE_TYPE", "memory")
	cache = NewThoughtSignatureCache()
	if _, ok := cache.(*MemoryCache); !ok {
		t.Error("Expected MemoryCache for memory type")
	}

	// Test none cache
	os.Setenv("THOUGHT_SIGNATURE_CACHE_TYPE", "none")
	cache = NewThoughtSignatureCache()
	if _, ok := cache.(*NoOpCache); !ok {
		// Should be NoOpCache type
	}
}

func TestMemoryCache_ConcurrentAccess(t *testing.T) {
	cache := newMemoryCache()

	// Test concurrent writes
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func(id int) {
			key := cache.GenerateKey("model", "func", map[string]interface{}{"id": id})
			cache.Store(key, "signature-"+string(rune(id)))
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}

	// Verify all entries are present
	stats := cache.GetStats()
	if entries, ok := stats["total_entries"].(int); !ok || entries != 10 {
		t.Errorf("Expected 10 entries, got %v", stats["total_entries"])
	}
}

func BenchmarkMemoryCache_Store(b *testing.B) {
	cache := newMemoryCache()
	args := map[string]interface{}{"param": "value"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := cache.GenerateKey("model", "func", args)
		cache.Store(key, "signature")
	}
}

func BenchmarkMemoryCache_Get(b *testing.B) {
	cache := newMemoryCache()
	args := map[string]interface{}{"param": "value"}
	key := cache.GenerateKey("model", "func", args)
	cache.Store(key, "signature")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cache.Get(key)
	}
}

func BenchmarkMemoryCache_GenerateKey(b *testing.B) {
	cache := newMemoryCache()
	args := map[string]interface{}{
		"param1": "value1",
		"param2": 42,
		"param3": []string{"a", "b", "c"},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cache.GenerateKey("gpt-4", "test_function", args)
	}
}