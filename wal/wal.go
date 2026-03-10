package wal

import (
	"bigTable/filesystem"
	"bigTable/types"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
)

type LogRecord struct {
	SeqNo    int64
	TabletID string
	Cell     *types.Cell
}

type CommitLog struct {
	mu      sync.RWMutex
	fs      *filesystem.FileSystem
	path    string
	seqNo   int64
	encoder *json.Encoder
	file    *os.File
}

func NewCommitLog(fs *filesystem.FileSystem, serverID string) (*CommitLog, error) {
	path := fmt.Sprintf("logs/%s%s", serverID, types.CommitLogSuffix)
	if err := fs.Create(path); err != nil {
		fs.Register(path)
	}
	fullPath := filepath.Join(types.GFSBaseDir, path)
	f, err := os.OpenFile(fullPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	cl := &CommitLog{
		fs:      fs,
		path:    fullPath,
		file:    f,
		encoder: json.NewEncoder(f),
	}
	return cl, nil
}

func (cl *CommitLog) Append(tabletID string, cell *types.Cell) (int64, error) {
	cl.mu.Lock()
	defer cl.mu.Unlock()

	cl.seqNo++
	rec := LogRecord{SeqNo: cl.seqNo, TabletID: tabletID, Cell: cell}
	if err := cl.encoder.Encode(rec); err != nil {
		return 0, err
	}
	return cl.seqNo, nil
}

func (cl *CommitLog) Sync() error {
	cl.mu.Lock()
	defer cl.mu.Unlock()

	return cl.file.Sync()
}

func (cl *CommitLog) ReadFrom(minSeq int64) ([]*LogRecord, error) {
	fullPath := filepath.Join(types.GFSBaseDir, cl.path)
	f, err := os.Open(fullPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	dec := json.NewDecoder(f)
	var records []*LogRecord
	for {
		var rec LogRecord
		if err := dec.Decode(&rec); err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
		if rec.SeqNo >= minSeq {
			records = append(records, &rec)
		}
	}
	return records, nil
}

func (cl *CommitLog) SeqNo() int64 {
	cl.mu.RLock()
	defer cl.mu.RUnlock()

	return cl.seqNo
}
