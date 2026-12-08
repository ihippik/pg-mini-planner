package planner

import (
	"fmt"
)

type Relation struct {
	Name        string
	Rows, Pages float64
}
type Path struct {
	Name                 string
	Rows, Startup, Total float64
	Children             []*Path
}

func (p *Path) Explain(indent string) string {
	s := fmt.Sprintf("%s%s cost=%.2f..%.2f rows=%.0f\n", indent, p.Name, p.Startup, p.Total, p.Rows)
	for _, c := range p.Children {
		s += c.Explain(indent + "  ")
	}
	return s
}

// V0: a single legal access method.
func Naive(r Relation) *Path { return &Path{Name: "Seq Scan on " + r.Name, Rows: r.Rows} }
