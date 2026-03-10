package types

type MutationType int

const (
	MutationSet MutationType = iota
	MutationDelete
	MutationWrite
	MutationDeleteFamily
)

type Mutation struct {
	Type      MutationType
	Col       Column
	Timestamp Timestamp
	Value     []byte
}
