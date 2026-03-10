package types

import (
	"time"
)

const (
	DefaultMemtableMaxSize          = 4 * 1024 * 1024 // 4 MB
	DefaultMajorCompactionThreshold = 5
	MetadataTableName               = "METADATA"
	RootTabletName                  = "root"
	MaxTabletsPerServer             = 1000
	LatestTimestamp                 = Timestamp(^uint64(0) >> 1) // MaxInt64
	GFSBaseDir                      = "/tmp/bigtable_gfs"
	CommitLogSuffix                 = ".log"
	SSTableSuffix                   = ".sst"
	DefaultMaxVersions              = 3
	ChubbyLeaseDuration             = 10 * time.Second
	MasterHeartbeatInterval         = 5 * time.Second
	TabletServerHeartbeatInterval   = 2 * time.Second
)
