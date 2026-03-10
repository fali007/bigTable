package types

import "strings"

type Cell struct {
	Row       RowKey
	Col       Column
	Timestamp Timestamp
	Value     []byte
	Deleted   bool
}

type CellKey struct {
	Row       string
	Family    string
	Qualifier string
	Timestamp Timestamp
}

func (c Cell) Key() CellKey {
	return CellKey{
		Row:       c.Row.String(),
		Family:    c.Col.Family,
		Qualifier: c.Col.Qualifier,
		Timestamp: c.Timestamp,
	}
}

func CompareCellKeys(a, b CellKey) int {
	if c := strings.Compare(a.Row, b.Row); c != 0 {
		return c
	}
	if c := strings.Compare(a.Family, b.Family); c != 0 {
		return c
	}
	if c := strings.Compare(a.Qualifier, b.Qualifier); c != 0 {
		return c
	}
	if a.Timestamp > b.Timestamp {
		return -1
	}
	if a.Timestamp < b.Timestamp {
		return 1
	}
	return 0
}
