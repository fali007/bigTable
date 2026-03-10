package types

import "bytes"

type RowRange struct {
	Start RowKey
	End   RowKey
}

func (r RowRange) Contains(key RowKey) bool {
	if r.Start != nil && bytes.Compare(key, r.Start) < 0 {
		return false
	}
	if r.End != nil && bytes.Compare(key, r.End) >= 0 {
		return false
	}
	return true
}
