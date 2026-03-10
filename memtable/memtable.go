package memtable

import (
	"bigTable/types"
	"bytes"
	"fmt"
	"sort"
	"sync"
)

type MemTableEntry struct {
	key  types.CellKey
	cell *types.Cell
}

type Memtable struct {
	mu      sync.RWMutex
	entries []MemTableEntry
	size    int64
	frozen  bool
	seqNo   int64
}

func NewMemtable(seqNo int64) *Memtable {
	return &Memtable{seqNo: seqNo}
}

func (m *Memtable) Size() int64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.size
}

func (m *Memtable) IsFrozen() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.frozen
}

func (m *Memtable) Freeze() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.frozen = true
}

func (m *Memtable) Insert(cell *types.Cell) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.IsFrozen() {
		return fmt.Errorf("memtable: write to frozen memtable")
	}
	key := cell.Key()
	idx := sort.Search(len(m.entries), func(i int) bool {
		return types.CompareCellKeys(m.entries[i].key, key) >= 0
	})
	if idx < len(m.entries) && types.CompareCellKeys(m.entries[idx].key, key) == 0 {
		oldSize := int64(len(m.entries[idx].cell.Value))
		m.entries[idx].cell = cell
		m.size += int64(len(cell.Value)) - oldSize
		return nil
	}
	entry := MemTableEntry{key: key, cell: cell}
	m.entries = append(m.entries, MemTableEntry{})
	copy(m.entries[idx+1:], m.entries[idx:])
	m.entries[idx] = entry
	m.size += int64(len(cell.Row)) + int64(len(cell.Col.Family)) + int64(len(cell.Col.Qualifier)) + int64(len(cell.Value)) + 16
	return nil
}

func (m *Memtable) Get(row types.RowKey, col types.Column, maxVersions int) []*types.Cell {
	m.mu.RLock()
	defer m.mu.RUnlock()

	startKey := types.CellKey{
		Row:       row.String(),
		Family:    col.Family,
		Qualifier: col.Qualifier,
		Timestamp: types.LatestTimestamp,
	}
	idx := sort.Search(len(m.entries), func(i int) bool {
		return types.CompareCellKeys(m.entries[i].key, startKey) >= 0
	})
	var result []*types.Cell
	for i := idx; i < len(m.entries); i++ {
		e := &m.entries[i]
		if e.key.Row != row.String() || e.key.Family != col.Family || e.key.Qualifier != col.Qualifier {
			break
		}
		result = append(result, e.cell)
		if maxVersions > 0 && len(result) >= maxVersions {
			break
		}
	}
	return result
}

func (m *Memtable) Scan(r types.RowRange, families map[string]bool) []*types.Cell {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var startKey types.CellKey
	if r.Start != nil {
		startKey = types.CellKey{Row: string(r.Start), Timestamp: types.LatestTimestamp}
	}
	idx := 0
	if r.Start != nil {
		idx = sort.Search(len(m.entries), func(i int) bool {
			return types.CompareCellKeys(m.entries[i].key, startKey) >= 0
		})
	}
	var result []*types.Cell
	for i := idx; i < len(m.entries); i++ {
		e := &m.entries[i]
		row := types.RowKey(e.key.Row)
		if !r.Contains(row) {
			if r.End != nil && bytes.Compare(row, r.End) >= 0 {
				break
			}
			continue
		}
		if families != nil && !families[e.key.Family] {
			continue
		}
		result = append(result, e.cell)
	}
	return result
}

type MemtableIterator struct {
	m   *Memtable
	idx int
}

func (m *Memtable) NewIterator() *MemtableIterator {
	return &MemtableIterator{m: m, idx: 0}
}

func (it *MemtableIterator) SeekTo(key types.CellKey) {
	it.m.mu.RLock()
	defer it.m.mu.RUnlock()

	it.idx = sort.Search(len(it.m.entries), func(i int) bool {
		return types.CompareCellKeys(it.m.entries[i].key, key) >= 0
	})
}

func (it *MemtableIterator) Valid() bool {
	it.m.mu.RLock()
	defer it.m.mu.RUnlock()

	return it.idx < len(it.m.entries)
}

func (it *MemtableIterator) Next() (*types.Cell, bool) {
	it.m.mu.RLock()
	defer it.m.mu.RUnlock()

	if it.idx >= len(it.m.entries) {
		return nil, false
	}
	cell := it.m.entries[it.idx].cell
	it.idx++
	return cell, true
}
