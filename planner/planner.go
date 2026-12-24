// Package planner models scan costs, selectivity and join order search.
package planner

import (
	"fmt"
	"math"
	"math/bits"
	"math/rand"
	"strings"
)

// Relation describes a table and its estimated size.
type Relation struct {
	Name        string
	Rows, Pages float64
}

// Path represents a candidate plan and its estimated costs.
type Path struct {
	Name                 string
	Rows, Startup, Total float64
	Children             []*Path
}

// Explain formats the plan tree with the given initial indentation.
func (p *Path) Explain(indent string) string {
	var out strings.Builder

	fmt.Fprintf(&out, "%s%s cost=%.2f..%.2f rows=%.0f\n", indent, p.Name, p.Startup, p.Total, p.Rows)

	for _, c := range p.Children {
		out.WriteString(c.Explain(indent + "  "))
	}

	return out.String()
}

// Naive returns the single legal access method.
func Naive(r Relation) *Path {
	return &Path{
		Name:     "Seq Scan on " + r.Name,
		Rows:     r.Rows,
		Startup:  0,
		Total:    0,
		Children: nil,
	}
}

// Costs holds unit prices for page reads and CPU operations.
type Costs struct{ Seq, Random, Tuple, Operator, IndexTuple float64 }

// DefaultCosts returns the cost parameters used in the demos.
func DefaultCosts() Costs {
	const (
		seqPageCost    = 1
		randomPageCost = 4
		tupleCost      = .01
		operatorCost   = .0025
		indexTupleCost = .005
	)

	return Costs{
		Seq:        seqPageCost,
		Random:     randomPageCost,
		Tuple:      tupleCost,
		Operator:   operatorCost,
		IndexTuple: indexTupleCost,
	}
}

// Seq estimates sequential scan cost, excluding projection and parallelism.
func Seq(r Relation, selectivity, quals float64, c Costs) *Path {
	p := Naive(r)
	p.Rows *= selectivity
	p.Total = r.Pages*c.Seq + r.Rows*(c.Tuple+quals*c.Operator)

	return p
}

// Index uses an illustrative index I/O model, not PostgreSQL's cost_index algorithm.
func Index(table Relation, selectivity float64, costs Costs) *Path {
	rows := table.Rows * selectivity

	const indexLevels = 3

	startup := indexLevels * costs.Random
	pages := math.Min(table.Pages, rows)

	return &Path{
		Name:     "Index Scan on " + table.Name,
		Rows:     rows,
		Startup:  startup,
		Children: nil,
		Total:    startup + pages*costs.Random + rows*(costs.Tuple+costs.IndexTuple+costs.Operator),
	}
}

// Cheapest returns the first minimum-cost non-nil path, or nil if none exist.
func Cheapest(paths ...*Path) *Path {
	var best *Path
	for _, p := range paths {
		if p != nil && (best == nil || p.Total < best.Total) {
			best = p
		}
	}

	return best
}

// Stats stores most common value frequencies (V3). Distinct is an absolute count.
type Stats struct {
	Distinct, NullFrac float64
	MCV                map[int]float64
}

// Eq estimates the fraction of rows matching a value.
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

// Independent combines two independent predicates (V4).
func Independent(a, b float64) float64 { return a * b }

// Dependent adjusts the second predicate for dependence on the first (V5).
func Dependent(a, b, d float64) float64 { return a * (d + (1-d)*b) }

// Join compares nested loop and hash joins with one shared key and fixed NDV.
// This deliberately omits sorting, parameterized paths, skew and spills.
func Join(left, right *Path, ndv float64, costs Costs) *Path {
	rows := left.Rows * right.Rows / math.Max(1, ndv)
	nested := &Path{
		Name:     "Nested Loop",
		Rows:     rows,
		Startup:  left.Startup + right.Startup,
		Total:    left.Total + left.Rows*right.Total + left.Rows*right.Rows*costs.Operator + rows*costs.Tuple,
		Children: []*Path{left, right},
	}
	hash := &Path{
		Name:     "Hash Join",
		Rows:     rows,
		Startup:  left.Startup + right.Total + right.Rows*costs.Operator,
		Total:    left.Total + right.Total + (left.Rows+right.Rows)*costs.Operator + rows*costs.Tuple,
		Children: []*Path{left, right},
	}

	return Cheapest(nested, hash)
}

func orderPlan(base []*Path, order []int, ndv float64, costs Costs) *Path {
	if len(order) == 0 {
		return nil
	}

	p := base[order[0]]
	for _, i := range order[1:] {
		p = Join(p, base[i], ndv, costs)
	}

	return p
}

// Result records the winning plan and the number of candidates evaluated.
type Result struct {
	Plan      *Path
	Evaluated int
}

// Brute evaluates every left-deep join order for up to ten relations (V6).
func Brute(base []*Path, ndv float64, costs Costs) Result {
	const maxRelations = 10

	var result Result
	if len(base) == 0 || len(base) > maxRelations {
		return result
	}

	order := make([]int, len(base))
	for i := range order {
		order[i] = i
	}

	var visit func(int)

	visit = func(pos int) {
		if pos == len(order) {
			result.Plan = Cheapest(result.Plan, orderPlan(base, order, ndv, costs))
			result.Evaluated++

			return
		}

		for i := pos; i < len(order); i++ {
			order[pos], order[i] = order[i], order[pos]
			visit(pos + 1)
			order[pos], order[i] = order[i], order[pos]
		}
	}
	visit(0)

	return result
}

// Dynamic uses left-deep DP over subsets (V7). One best path per subset is valid only in
// this toy model (same output rows and no interesting physical properties).
func Dynamic(base []*Path, ndv float64, costs Costs) Result {
	var result Result

	const maxRelations = 20

	size := len(base)
	if size == 0 || size > maxRelations {
		return result
	}

	end := uint64(1) << size

	memo := make(map[uint64]*Path)
	for i, p := range base {
		memo[uint64(1)<<i] = p
	}

	for mask := uint64(1); mask < end; mask++ {
		if bits.OnesCount64(mask) == 1 {
			continue
		}

		for index := range size {
			bit := uint64(1) << index
			if mask&bit == 0 {
				continue
			}

			p := Join(memo[mask^bit], base[index], ndv, costs)
			memo[mask] = Cheapest(memo[mask], p)
			result.Evaluated++
		}
	}

	result.Plan = memo[end-1]

	return result
}

// Genetic runs a seeded evolutionary search with order crossover and swap mutation.
func Genetic(base []*Path, ndv float64, costs Costs, seed int64, population, generations int) Result {
	const minPopulation = 2

	var result Result

	size := len(base)
	if size == 0 || population < minPopulation || generations < 1 {
		return result
	}

	rng := rand.New(rand.NewSource(seed)) // #nosec G404 -- Repeatable simulation, no secrets.

	pop := make([][]int, population)

	for i := range pop {
		pop[i] = rng.Perm(size)
	}

	for range generations {
		scores := make([]*Path, len(pop))
		best := 0

		for index, order := range pop {
			scores[index] = orderPlan(base, order, ndv, costs)
			result.Plan = Cheapest(result.Plan, scores[index])
			result.Evaluated++

			if scores[index].Total < scores[best].Total {
				best = index
			}
		}

		pop = nextGeneration(rng, pop, scores, best)
	}

	return result
}

func nextGeneration(rng *rand.Rand, pop [][]int, scores []*Path, best int) [][]int {
	population := len(pop)
	pick := func() []int {
		a, b := rng.Intn(population), rng.Intn(population)
		if scores[a].Total < scores[b].Total {
			return pop[a]
		}

		return pop[b]
	}
	next := make([][]int, population)

	next[0] = pop[best]

	for i := 1; i < population; i++ {
		next[i] = breed(rng, pick(), pick())
	}

	return next
}

func breed(rng *rand.Rand, first, second []int) []int {
	const mutationRate = .2

	size := len(first)
	cut := rng.Intn(size + 1)
	child := make([]int, cut, size)
	copy(child, first[:cut])

	used := make([]bool, size)

	for _, x := range child {
		used[x] = true
	}

	for _, x := range second {
		if !used[x] {
			child = append(child, x)
		}
	}

	if rng.Float64() < mutationRate {
		a, b := rng.Intn(size), rng.Intn(size)
		child[a], child[b] = child[b], child[a]
	}

	return child
}

// ChooseCustom applies the V9 auto policy. A negative generic cost means unknown.
func ChooseCustom(executions int, averageCustom, generic float64) bool {
	const initialCustomPlans = 5

	return executions < initialCustomPlans || (generic >= 0 && generic >= averageCustom)
}
