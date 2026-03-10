package sstable

import (
	"bigTable/bloomfilter"
	"bigTable/filesystem"
	"bigTable/types"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"sort"
	"sync"
)

type SSTableReader struct {
	path   string
	fs     *filesystem.FileSystem
	data   []byte
	index  SSTableIndex
	bloom  *bloomfilter.BloomFilter
	mu     sync.RWMutex
	loaded bool
}

func NewSSTableReader(path string, fs *filesystem.FileSystem) *SSTableReader {
	return &SSTableReader{
		path: path,
		fs:   fs,
	}
}

func (r *SSTableReader) load() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.loaded {
		return nil
	}
	data, err := r.fs.Read(r.path)
	if err != nil {
		return err
	}
	if len(data) < 20 {
		return fmt.Errorf("sstable: file too small")
	}
	footerStart := len(data) - 20
	rd := bytes.NewReader(data[footerStart:])
	var indexOffset, bloomOffset int64
	var magic uint32
	binary.Read(rd, binary.LittleEndian, &indexOffset)
	binary.Read(rd, binary.LittleEndian, &bloomOffset)
	binary.Read(rd, binary.LittleEndian, &magic)
	if magic != SSTableMagic {
		return fmt.Errorf("sstable: invalid magic %x", magic)
	}

	indexRd := bytes.NewReader(data[indexOffset:bloomOffset])
	decoder := json.NewDecoder(indexRd)
	if err := decoder.Decode(&r.index); err != nil {
		return fmt.Errorf("sstable: index decode: %w", err)
	}
	bloomRd := bytes.NewReader(data[bloomOffset:footerStart])
	bloom_decoder := json.NewDecoder(bloomRd)
	r.bloom = &bloomfilter.BloomFilter{}
	if err = bloom_decoder.Decode(&r.bloom); err != nil {
		return fmt.Errorf("sstable: bloom decode: %w", err)
	}
	r.loaded = true
	return nil
}

func (r *SSTableReader) MightContain(row types.RowKey, col types.Column) bool {
	if err := r.load(); err != nil {
		return true
	}
	bloomKey := fmt.Sprintf("%s\x00%s\x00%s", row, col.Family, col.Qualifier)
	return r.bloom.MightContain([]byte(bloomKey))
}

func (r *SSTableReader) readBlock(offsset, nextOffset int64) ([]*types.Cell, error) {
	if err := r.load(); err != nil {
		return nil, err
	}
	end := nextOffset
	if end <= 0 || end > int64(len(r.data)-20) {
		footerStart := int64(len(r.data) - 20)
		rd := bytes.NewReader(r.data[footerStart:])
		var indexOffset int64
		binary.Read(rd, binary.LittleEndian, &indexOffset)
		end = indexOffset
	}
	if offsset >= end {
		return nil, nil
	}
	blockData := r.data[offsset:end]
	if len(blockData) < 4 {
		return nil, nil
	}
	numCells := binary.LittleEndian.Uint32(blockData[:4])
	decoder := json.NewDecoder(bytes.NewReader(blockData[4:]))
	cells := make([]*types.Cell, 0, numCells)
	for i := uint32(0); i < numCells; i++ {
		var c types.Cell
		if err := decoder.Decode(&c); err != nil {
			break
		}
		cells = append(cells, &c)
	}
	return cells, nil
}

func (r *SSTableReader) Get(row types.RowKey, col types.Column, maxVersions int) ([]*types.Cell, error) {
	if !r.MightContain(row, col) {
		return nil, nil
	}
	if err := r.load(); err != nil {
		return nil, err
	}
	targetKey := types.CellKey{
		Row:       row.String(),
		Family:    col.Family,
		Qualifier: col.Qualifier,
		Timestamp: types.LatestTimestamp,
	}
	blockIndex := sort.Search(len(r.index.FirstKeys), func(i int) bool {
		return types.CompareCellKeys(r.index.FirstKeys[i], targetKey) > 0
	}) - 1
	blockIndex = max(blockIndex, 0)
	var result []*types.Cell
	for idx := 0; idx < len(r.index.BlockOffsets); idx++ {
		nextOffset := int64(0)
		if idx+1 < len(r.index.BlockOffsets) {
			nextOffset = r.index.BlockOffsets[idx+1]
		}
		cells, err := r.readBlock(r.index.BlockOffsets[idx], nextOffset)
		if err != nil {
			return nil, err
		}
		for _, cell := range cells {
			if row.String() == cell.Row.String() && col.Family == cell.Col.Family && col.Qualifier == cell.Col.Qualifier {
				result = append(result, cell)
				if maxVersions > 0 && len(result) >= maxVersions {
					return result, nil
				}
			}
		}
		if len(cells) > 0 && bytes.Compare(cells[len(cells)-1].Row, row) > 0 {
			break
		}
	}
	return result, nil
}

func (r *SSTableReader) Scan(rng types.RowRange, families map[string]bool) ([]*types.Cell, error) {
	if err := r.load(); err != nil {
		return nil, err
	}
	var result []*types.Cell
	footerIndex := int64(len(r.data) - 20)
	rd := bytes.NewReader(r.data[footerIndex:])
	var indexOffset int64
	binary.Read(rd, binary.LittleEndian, &indexOffset)

	for bi, offset := range r.index.BlockOffsets {
		nextOffset := int64(0)
		if bi+1 < len(r.index.BlockOffsets) {
			nextOffset = r.index.BlockOffsets[bi+1]
		} else {
			nextOffset = indexOffset
		}
		cells, err := r.readBlock(offset, nextOffset)
		if err != nil {
			return nil, err
		}
		for _, cell := range cells {
			if !rng.Contains(cell.Row) {
				if rng.End != nil && bytes.Compare(cell.Row, rng.End) >= 0 {
					return result, nil
				}
				continue
			}
			if families != nil && !families[cell.Col.Family] {
				continue
			}
			result = append(result, cell)
		}
	}
	return result, nil
}
