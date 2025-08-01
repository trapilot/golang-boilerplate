package cache

import (
	"context"
	"time"
)

// CacheStats represents cache statistics
type CacheStats struct {
	Type        string    `json:"type"`
	Hits        int64     `json:"hits"`
	Misses      int64     `json:"misses"`
	Sets        int64     `json:"sets"`
	Deletes     int64     `json:"deletes"`
	Clears      int64     `json:"clears"`
	Evictions   int64     `json:"evictions"`
	Keys        int       `json:"keys"`
	Size        int64     `json:"size"`
	MaxSize     int64     `json:"max_size"`
	HitRate     float64   `json:"hit_rate"`
	LastAccess  time.Time `json:"last_access"`
	MemoryUsage int64     `json:"memory_usage,omitempty"`
}

// Cache represents a generic cache interface
type Cache interface {
	Get(ctx context.Context, key string) (interface{}, error)
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
	Clear(ctx context.Context) error
	Exists(ctx context.Context, key string) (bool, error)
	GetStats() CacheStats
	Close() error
	Ping(ctx context.Context) error
	Connect(ctx context.Context) error
}
