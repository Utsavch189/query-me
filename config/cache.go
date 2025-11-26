package config

import "github.com/dgraph-io/ristretto"

var QueryCache *ristretto.Cache

func InitCache() {
	cache, _ := ristretto.NewCache(&ristretto.Config{
		NumCounters: 1e7,
		MaxCost:     1 << 30, // 1 GB
		BufferItems: 64,
	})
	QueryCache = cache
}
