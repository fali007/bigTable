package types

import (
	"bytes"
	"fmt"
)

type RowKey []byte

func (r RowKey) String() string { return string(r) }
func (r RowKey) Compare(other RowKey) int {
	fmt.Println("Comparing RowKeys")
	return bytes.Compare(r, other)
}
