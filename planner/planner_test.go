package planner_test

import (
	"math"
	"testing"

	"github.com/ihippik/pg-mini-planner/planner"
)

func TestScan(t *testing.T) {
	t.Parallel()

	const (
		selectivity  = .001
		userCount    = 1e6
		userPages    = 10000
		expectedCost = 22500
	)

	costs := planner.DefaultCosts()

	users := planner.Relation{Name: "users", Rows: userCount, Pages: userPages}

	if planner.Seq(users, 1, 1, costs).Total != expectedCost {
		t.Fatal("cost")
	}

	seq := planner.Seq(users, selectivity, 1, costs)
	index := planner.Index(users, selectivity, costs)

	winner := planner.Cheapest(seq, index)
	if winner.Name != "Index Scan on users" {
		t.Fatal("selective")
	}
}

func TestStats(t *testing.T) {
	t.Parallel()

	const (
		distinct          = 100
		commonValue       = 42
		commonFrequency   = .8
		frequency         = .01
		tolerance         = 1e-12
		residualFrequency = (1 - commonFrequency) / (distinct - 1)
	)

	s := planner.Stats{Distinct: distinct, NullFrac: 0, MCV: map[int]float64{commonValue: commonFrequency}}
	if s.Eq(commonValue) != commonFrequency || math.Abs(s.Eq(1)-residualFrequency) > tolerance {
		t.Fatal("MCV")
	}

	if math.Abs(planner.Independent(frequency, frequency)-.0001) > tolerance ||
		planner.Dependent(frequency, frequency, 1) != frequency {
		t.Fatal("dependencies")
	}
}

func TestSearch(t *testing.T) {
	t.Parallel()

	const (
		distinct    = 100
		rowsPerPage = 10
		seed        = 42
		population  = 20
		generations = 20
		tolerance   = 1e-8
	)

	costs := planner.DefaultCosts()
	sizes := []float64{10, 200, 3000, 50}

	paths := make([]*planner.Path, 0, len(sizes))

	for _, n := range sizes {
		paths = append(paths, planner.Seq(planner.Relation{Name: "t", Rows: n, Pages: n / rowsPerPage}, 1, 0, costs))
	}

	brute, dynamic := planner.Brute(paths, distinct, costs), planner.Dynamic(paths, distinct, costs)
	if math.Abs(brute.Plan.Total-dynamic.Plan.Total) > tolerance {
		t.Fatalf("brute=%v dp=%v", brute.Plan.Total, dynamic.Plan.Total)
	}

	genetic := planner.Genetic(paths, distinct, costs, seed, population, generations)
	if genetic.Plan.Total < brute.Plan.Total-tolerance {
		t.Fatal("genetic below exhaustive")
	}

	if planner.Genetic(paths, distinct, costs, seed, population, generations).Plan.Total != genetic.Plan.Total {
		t.Fatal("seed")
	}
}

func TestCache(t *testing.T) {
	t.Parallel()

	const (
		average   = 100
		threshold = 5
	)

	if !planner.ChooseCustom(threshold-1, average, 10) ||
		planner.ChooseCustom(threshold, average, 90) ||
		!planner.ChooseCustom(threshold, average, average) {
		t.Fatal("cache")
	}
}
