package planner

import (
	"fmt"
	"math"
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

// V2: illustrative index I/O model, not PostgreSQL's cost_index algorithm.
func Index(r Relation, s float64, c Costs) *Path {
	rows := r.Rows * s
	startup := 3 * c.Random
	pages := math.Min(r.Pages, rows)
	return &Path{Name: "Index Scan on " + r.Name, Rows: rows, Startup: startup, Total: startup + pages*c.Random + rows*(c.Tuple+c.IndexTuple+c.Operator)}
}
func Cheapest(paths ...*Path) *Path {
	var best *Path
	for _, p := range paths {
		if p != nil && (best == nil || p.Total < best.Total) {
			best = p
		}
	}
	return best
}
