package types

import (
	"fmt"
	"sync"
)

type TableSchema struct {
	Name           string
	ColumnFamilies map[string]*ColumnFamily
	mu             sync.RWMutex
}

func NewTableSchema(name string) *TableSchema {
	return &TableSchema{
		Name:           name,
		ColumnFamilies: make(map[string]*ColumnFamily),
	}
}

func (s *TableSchema) AddColumnFamily(cf *ColumnFamily) error {
	s.mu.Lock()
	defer s.mu.RUnlock()
	if _, exist := s.ColumnFamilies[cf.Name]; exist {
		return fmt.Errorf("column family %q already exists", cf.Name)
	}
	if cf.MaxVersions == 0 {
		cf.MaxVersions = DefaultMaxVersions
	}
	s.ColumnFamilies[cf.Name] = cf
	return nil
}

func (s *TableSchema) GetColumnFamily(name string) (*ColumnFamily, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cf, ok := s.ColumnFamilies[name]
	return cf, ok
}
