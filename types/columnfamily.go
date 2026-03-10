package types

import (
	"sync"
	"time"
)

type ColumnFamily struct {
	Name        string
	MaxVersions int
	TTL         time.Duration
	Compression string
	BloomFilter bool
	InMemory    bool
	mu          sync.RWMutex
}
