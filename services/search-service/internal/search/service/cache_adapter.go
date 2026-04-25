package service

import (
	"context"
	"time"

	"cinematique/shared/pkg/cache"
)

// cacheAdapter адаптирует shared/pkg/cache.Cache к локальному интерфейсу Cache
type cacheAdapter struct {
	cache *cache.Cache
}

// NewCacheAdapter создает адаптер для cache
func NewCacheAdapter(c *cache.Cache) Cache {
	if c == nil {
		return nil
	}
	return &cacheAdapter{cache: c}
}

// Get получает значение по ключу
func (a *cacheAdapter) Get(ctx context.Context, key string) (string, error) {
	return a.cache.Get(ctx, key)
}

// Set сохраняет значение с TTL
func (a *cacheAdapter) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return a.cache.Set(ctx, key, value, expiration)
}
