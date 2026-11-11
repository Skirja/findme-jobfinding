package llm

import (
	"context"
	"time"
)

// MemoryCache is an in-process Cache for tests.
type MemoryCache struct{}

// NewMemoryCache returns an empty MemoryCache.
func NewMemoryCache() *MemoryCache { return &MemoryCache{} }

// Get implements Cache.
func (c *MemoryCache) Get(context.Context, string) ([]byte, bool, error) { return nil, false, nil }

// Set implements Cache.
func (c *MemoryCache) Set(context.Context, string, []byte, time.Duration) error { return nil }
