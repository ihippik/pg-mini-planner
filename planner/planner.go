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

type Costs struct{ Seq, Random, Tuple, Operator, IndexTuple float64 }

func DefaultCosts() Costs { return Costs{1, 4, .01, .0025, .005} }

// V1: simplified sequential scan cost, excluding projection and parallelism.
func Seq(r Relation, selectivity, quals float64, c Costs) *Path {
	p := Naive(r)
	p.Rows *= selectivity
	p.Total = r.Pages*c.Seq + r.Rows*(c.Tuple+quals*c.Operator)
	return p
}
