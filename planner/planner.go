package planner

import (
	"fmt"
	"math"
	"math/bits"
	"math/rand"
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

// V6: synthetic inner equijoins with one shared key and fixed NDV.
// This deliberately omits sorting, parameterized paths, skew and spills.
func Join(a, b *Path, ndv float64, c Costs) *Path {
	rows := a.Rows * b.Rows / math.Max(1, ndv)
	nested := &Path{Name: "Nested Loop", Rows: rows, Startup: a.Startup + b.Startup, Total: a.Total + a.Rows*b.Total + a.Rows*b.Rows*c.Operator, Children: []*Path{a, b}}
	hash := &Path{Name: "Hash Join", Rows: rows, Startup: a.Startup + b.Total + b.Rows*c.Operator, Total: a.Total + b.Total + (a.Rows+b.Rows)*c.Operator + rows*c.Tuple, Children: []*Path{a, b}}
	nested.Total += rows * c.Tuple
	return Cheapest(nested, hash)
}
func orderPlan(base []*Path, order []int, ndv float64, c Costs) *Path {
	if len(order) == 0 {
		return nil
	}
	p := base[order[0]]
	for _, i := range order[1:] {
		p = Join(p, base[i], ndv, c)
	}
	return p
}

type Result struct {
	Plan      *Path
	Evaluated int
}

func Brute(base []*Path, ndv float64, c Costs) Result {
	var result Result
	if len(base) == 0 || len(base) > 10 {
		return result
	}
	order := make([]int, len(base))
	for i := range order {
		order[i] = i
	}
	var visit func(int)
	visit = func(k int) {
		if k == len(order) {
			result.Plan = Cheapest(result.Plan, orderPlan(base, order, ndv, c))
			result.Evaluated++
			return
		}
		for i := k; i < len(order); i++ {
			order[k], order[i] = order[i], order[k]
			visit(k + 1)
			order[k], order[i] = order[i], order[k]
		}
	}
	visit(0)
	return result
}

// V7: left-deep DP over subsets. One best path per subset is valid only in
// this toy model (same output rows and no interesting physical properties).
func Dynamic(base []*Path, ndv float64, c Costs) Result {
	var result Result
	n := len(base)
	if n == 0 || n > 20 {
		return result
	}
	end := uint64(1) << n
	memo := make(map[uint64]*Path)
	for i, p := range base {
		memo[uint64(1)<<i] = p
	}
	for mask := uint64(1); mask < end; mask++ {
		if bits.OnesCount64(mask) < 2 {
			continue
		}
		for i := 0; i < n; i++ {
			bit := uint64(1) << i
			if mask&bit == 0 {
				continue
			}
			p := Join(memo[mask^bit], base[i], ndv, c)
			memo[mask] = Cheapest(memo[mask], p)
			result.Evaluated++
		}
	}
	result.Plan = memo[end-1]
	return result
}

// V8: seeded evolutionary search with order crossover and swap mutation.
func Genetic(base []*Path, ndv float64, c Costs, seed int64, population, generations int) Result {
	var result Result
	n := len(base)
	if n == 0 || population < 2 || generations < 1 {
		return result
	}
	rng := rand.New(rand.NewSource(seed))
	pop := make([][]int, population)
	for i := range pop {
		pop[i] = rng.Perm(n)
	}
	for g := 0; g < generations; g++ {
		scores := make([]*Path, len(pop))
		best := 0
		for i, o := range pop {
			scores[i] = orderPlan(base, o, ndv, c)
			result.Plan = Cheapest(result.Plan, scores[i])
			result.Evaluated++
			if scores[i].Total < scores[best].Total {
				best = i
			}
		}
		pick := func() []int {
			a, b := rng.Intn(population), rng.Intn(population)
			if scores[a].Total < scores[b].Total {
				return pop[a]
			}
			return pop[b]
		}
		next := make([][]int, population)
		next[0] = append([]int(nil), pop[best]...)
		for i := 1; i < population; i++ {
			a, b := pick(), pick()
			k := rng.Intn(n + 1)
			child := append([]int(nil), a[:k]...)
			used := make([]bool, n)
			for _, x := range child {
				used[x] = true
			}
			for _, x := range b {
				if !used[x] {
					child = append(child, x)
				}
			}
			if rng.Float64() < .2 {
				a, b := rng.Intn(n), rng.Intn(n)
				child[a], child[b] = child[b], child[a]
			}
			next[i] = child
		}
		pop = next
	}
	return result
}

// V9: simplified auto policy; generic < 0 means not yet estimated.
func ChooseCustom(n int, averageCustom, generic float64) bool {
	return n < 5 || (generic >= 0 && generic >= averageCustom)
}
