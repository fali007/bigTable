package types

import (
	"fmt"
	"strings"
)

type Column struct {
	Family    string
	Qualifier string
}

func (c Column) String() string { return c.Family + ":" + c.Qualifier }
func ParseColumn(s string) (Column, error) {
	parts := strings.SplitN(s, ":", 2)
	if len(parts) != 2 {
		return Column{}, fmt.Errorf("Invalid column %q: Must follow Family:Qualifier", s)
	}
	return Column{Family: parts[0], Qualifier: parts[1]}, nil
}
