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

// V3: MCV and uniform residual mass. Distinct is an absolute count.
type Stats struct {
	Distinct, NullFrac float64
	MCV                map[int]float64
}

func (s Stats) Eq(v int) float64 {
	if f, ok := s.MCV[v]; ok {
		return f
	}
	mass := 1 - s.NullFrac
	for _, f := range s.MCV {
		mass -= f
	}
	n := s.Distinct - float64(len(s.MCV))
	if n <= 0 {
		return 0
	}
	return math.Max(0, mass/n)
}

// V4/V5: compatible equality predicates and directed functional dependence.
func Independent(a, b float64) float64  { return a * b }
func Dependent(a, b, d float64) float64 { return a * (d + (1-d)*b) }
