package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"go-web-app/pkg/config"
	"go-web-app/pkg/errors"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
)

// Provider represents supported cache providers
type Provider string

const (
	ProviderRedis     Provider = "redis"
	ProviderMemcached Provider = "memcached"
	ProviderInMemory  Provider = "memory"
)

// NewCache creates a new cache instance based on the provider
func NewCache(cfg *config.CacheConfig) (Cache, error) {
	provider := Provider(cfg.Provider)

	switch provider {
	case ProviderRedis:
		addr := fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port)
		return NewRedisCache(addr, cfg.Redis.Password, cfg.Redis.DB), nil
	case ProviderMemcached:
		// TODO: Implement Memcached support
		return nil, errors.NewValidationError("memcached provider not yet implemented")
	case ProviderInMemory:
		return NewMemoryCache(cfg.DefaultTTL), nil
	default:
		return nil, errors.NewValidationError(fmt.Sprintf("unsupported cache provider: %s", provider))
	}
}

// MemoryCache implements an in-memory cache
type MemoryCache struct {
	data      map[string]*cacheItem
	mutex     sync.RWMutex
	ttl       time.Duration
	cleanupCh chan struct{}
	stats     CacheStats
}

type cacheItem struct {
	value     interface{}
	expiresAt time.Time
}

// NewMemoryCache creates a new in-memory cache
func NewMemoryCache(ttl time.Duration) Cache {
	cache := &MemoryCache{
		data:      make(map[string]*cacheItem),
		ttl:       ttl,
		cleanupCh: make(chan struct{}),
		stats: CacheStats{
			Type: "memory",
		},
	}

	// Start cleanup goroutine
	go cache.cleanup()

	return cache
}

// Get retrieves a value from the cache
func (c *MemoryCache) Ping(ctx context.Context) error {
	return nil
}

func (c *MemoryCache) Connect(ctx context.Context) error {
	return c.Ping(ctx)
}

func (c *MemoryCache) Get(ctx context.Context, key string) (interface{}, error) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	item, exists := c.data[key]
	if !exists {
		c.stats.Misses++
		return nil, NewCacheError("get", ErrNotFound)
	}

	if time.Now().After(item.expiresAt) {
		c.stats.Misses++
		delete(c.data, key)
		return nil, NewCacheError("get", ErrNotFound)
	}

	c.stats.Hits++
	return item.value, nil
}

// Set stores a value in the cache
func (c *MemoryCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if ttl == 0 {
		ttl = c.ttl
	}

	c.data[key] = &cacheItem{
		value:     value,
		expiresAt: time.Now().Add(ttl),
	}

	c.stats.Sets++
	return nil
}

// Delete removes a value from the cache
func (c *MemoryCache) Delete(ctx context.Context, key string) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	delete(c.data, key)
	c.stats.Deletes++
	return nil
}

// Clear removes all values from the cache
func (c *MemoryCache) Clear(ctx context.Context) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.data = make(map[string]*cacheItem)
	c.stats.Clears++
	return nil
}

// Exists checks if a key exists in the cache
func (c *MemoryCache) Exists(ctx context.Context, key string) (bool, error) {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	item, exists := c.data[key]
	if !exists {
		return false, nil
	}

	if time.Now().After(item.expiresAt) {
		delete(c.data, key)
		return false, nil
	}

	return true, nil
}

// GetStats returns cache statistics
func (c *MemoryCache) GetStats() CacheStats {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	stats := c.stats
	stats.Keys = len(c.data)

	if stats.Hits+stats.Misses > 0 {
		stats.HitRate = float64(stats.Hits) / float64(stats.Hits+stats.Misses)
	}

	return stats
}

// Close closes the cache and stops cleanup
func (c *MemoryCache) Close() error {
	close(c.cleanupCh)
	return nil
}

// cleanup removes expired items periodically
func (c *MemoryCache) cleanup() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.removeExpired()
		case <-c.cleanupCh:
			return
		}
	}
}

func (c *MemoryCache) removeExpired() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	now := time.Now()
	for key, item := range c.data {
		if now.After(item.expiresAt) {
			delete(c.data, key)
		}
	}
}

// RedisCache implements a Redis-based cache (placeholder for future implementation)
type RedisCache struct {
	client *redis.Client
	stats  CacheStats
}

// NewRedisCache creates a new Redis cache (placeholder)
func NewRedisCache(addr, password string, db int) Cache {
	opts := &redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
		// PoolSize:     r.config.Redis.PoolSize,
		// MinIdleConns: r.config.Redis.MinIdleConns,
		// MaxRetries:   r.config.Redis.MaxRetries,
		// DialTimeout:  time.Duration(r.config.Redis.DialTimeout) * time.Second,
		// ReadTimeout:  time.Duration(r.config.Redis.ReadTimeout) * time.Second,
		// WriteTimeout: time.Duration(r.config.Redis.WriteTimeout) * time.Second,
		// IdleTimeout:  time.Duration(r.config.Redis.IdleTimeout) * time.Second,
	}
	return &RedisCache{
		client: redis.NewClient(opts),
		stats: CacheStats{
			Type: "redis",
		},
	}
}

// Placeholder implementations for Redis cache
func (c *RedisCache) Ping(ctx context.Context) error {
	if c.client == nil {
		return NewCacheError("ping", fmt.Errorf("cache not connected"))
	}

	if err := c.client.Ping(ctx).Err(); err != nil {
		return NewCacheError("ping", fmt.Errorf("cache ping failed: %s", err))
	}

	return nil
}

func (c *RedisCache) Connect(ctx context.Context) error {
	return c.Ping(ctx)
}

func (c *RedisCache) Get(ctx context.Context, key string) (interface{}, error) {
	return nil, NewCacheError("get", fmt.Errorf("redis cache not implemented"))
}

func (c *RedisCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	return NewCacheError("set", fmt.Errorf("redis cache not implemented"))
}

func (c *RedisCache) Delete(ctx context.Context, key string) error {
	return NewCacheError("delete", fmt.Errorf("redis cache not implemented"))
}

func (c *RedisCache) Clear(ctx context.Context) error {
	return NewCacheError("clear", fmt.Errorf("redis cache not implemented"))
}

func (c *RedisCache) Exists(ctx context.Context, key string) (bool, error) {
	return false, NewCacheError("exists", fmt.Errorf("redis cache not implemented"))
}

func (c *RedisCache) GetStats() CacheStats {
	return c.stats
}

func (c *RedisCache) Close() error {
	return nil
}

// CacheManager provides a unified interface for multiple cache backends
type CacheManager struct {
	primary   Cache
	secondary Cache
	config    CacheConfig
}

type CacheConfig struct {
	UseFallback bool
	Serializer  Serializer
}

type Serializer interface {
	Serialize(interface{}) ([]byte, error)
	Deserialize([]byte, interface{}) error
}

type JSONSerializer struct{}

func (s *JSONSerializer) Serialize(v interface{}) ([]byte, error) {
	return json.Marshal(v)
}

func (s *JSONSerializer) Deserialize(data []byte, v interface{}) error {
	return json.Unmarshal(data, v)
}

// NewCacheManager creates a new cache manager
func NewCacheManager(primary, secondary Cache, config CacheConfig) *CacheManager {
	if config.Serializer == nil {
		config.Serializer = &JSONSerializer{}
	}

	return &CacheManager{
		primary:   primary,
		secondary: secondary,
		config:    config,
	}
}

// Get retrieves a value, trying primary cache first, then secondary if enabled
func (cm *CacheManager) Get(ctx context.Context, key string) (interface{}, error) {
	value, err := cm.primary.Get(ctx, key)
	if err == nil {
		return value, nil
	}

	if cm.config.UseFallback && cm.secondary != nil {
		return cm.secondary.Get(ctx, key)
	}

	return nil, err
}

// Set stores a value in both primary and secondary caches
func (cm *CacheManager) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	err := cm.primary.Set(ctx, key, value, ttl)

	if cm.secondary != nil {
		// Don't fail if secondary cache fails
		_ = cm.secondary.Set(ctx, key, value, ttl)
	}

	return err
}

// Delete removes a value from both caches
func (cm *CacheManager) Delete(ctx context.Context, key string) error {
	err := cm.primary.Delete(ctx, key)

	if cm.secondary != nil {
		_ = cm.secondary.Delete(ctx, key)
	}

	return err
}

// Clear removes all values from both caches
func (cm *CacheManager) Clear(ctx context.Context) error {
	err := cm.primary.Clear(ctx)

	if cm.secondary != nil {
		_ = cm.secondary.Clear(ctx)
	}

	return err
}

// Exists checks if a key exists in the primary cache
func (cm *CacheManager) Exists(ctx context.Context, key string) (bool, error) {
	return cm.primary.Exists(ctx, key)
}

// GetStats returns combined statistics from both caches
func (cm *CacheManager) GetStats() CacheStats {
	primaryStats := cm.primary.GetStats()

	if cm.secondary != nil {
		secondaryStats := cm.secondary.GetStats()
		primaryStats.Hits += secondaryStats.Hits
		primaryStats.Misses += secondaryStats.Misses
		primaryStats.Sets += secondaryStats.Sets
		primaryStats.Deletes += secondaryStats.Deletes
		primaryStats.Clears += secondaryStats.Clears

		if primaryStats.Hits+primaryStats.Misses > 0 {
			primaryStats.HitRate = float64(primaryStats.Hits) / float64(primaryStats.Hits+primaryStats.Misses)
		}
	}

	return primaryStats
}

// Close closes both caches
func (cm *CacheManager) Close() error {
	var err error

	if cm.primary != nil {
		err = cm.primary.Close()
	}

	if cm.secondary != nil {
		if closeErr := cm.secondary.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}

	return err
}
