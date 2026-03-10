package tablet

import (
	"bigTable/cache"
	"bigTable/filesystem"
	"bigTable/memtable"
	"bigTable/sstable"
	"bigTable/types"
	"bigTable/wal"
	"fmt"
	"sync"
)

type TabletState int

const (
	TabletLoading TabletState = iota
	TabletServing
	TabletCompacting
	TabletUnloading
)

type TabletID struct {
	Table    string
	StartKey types.RowKey
	EndKey   types.RowKey
}

func (t *TabletID) String() string {
	end := "∞"
	if t.EndKey != nil {
		end = t.EndKey.String()
	}
	return fmt.Sprintf("%s[%s,%s)", t.Table, t.StartKey.String(), end)
}

type Tablet struct {
	ID           TabletID
	Schema       *types.TableSchema
	state        TabletState
	stateMu      sync.RWMutex
	memTable     *memtable.Memtable
	immuMemTable []*memtable.Memtable
	memMu        sync.RWMutex
	ssTables     []*sstable.SSTableReader
	ssMu         sync.RWMutex
	blockCache   *cache.BlockCache
	scanCache    *cache.ScanCache
	compacting   int
	minorFlushch chan struct{}
	majorFlushch chan struct{}
	readCount    int64
	writeCount   int64
	byteRead     int64
	log          *wal.CommitLog
	fs           *filesystem.FileSystem
}

func NewTablet(id TabletID, schema *types.TableSchema, log *wal.CommitLog, fs *filesystem.FileSystem) *Tablet {
	return &Tablet{
		ID:           id,
		Schema:       schema,
		state:        TabletLoading,
		memTable:     memtable.NewMemtable(0),
		log:          log,
		fs:           fs,
		blockCache:   cache.NewBlockCache(128),
		scanCache:    cache.NewScanCache(256),
		minorFlushch: make(chan struct{}, 1),
		majorFlushch: make(chan struct{}, 1),
	}
}
