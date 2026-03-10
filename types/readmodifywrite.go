package types

type ReadModifyWrite struct {
	Col       Column
	Increment int64
	Append    []byte
}
