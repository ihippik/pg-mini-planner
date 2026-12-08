package planner

import (
	"math"
	"testing"
)

func TestScan(t *testing.T) {
	c := DefaultCosts()
	r := Relation{"users", 1e6, 10000}
	if Seq(r, 1, 1, c).Total != 22500 {
		t.Fatal("cost")
	}
	if Cheapest(Seq(r, .001, 1, c), Index(r, .001, c)).Name != "Index Scan on users" {
		t.Fatal("selective")
	}
}
func TestStats(t *testing.T) {
	s := Stats{100, 0, map[int]float64{42: .8}}
	if s.Eq(42) != .8 || math.Abs(s.Eq(1)-.2/99) > 1e-12 {
		t.Fatal("MCV")
	}
	if math.Abs(Independent(.01, .01)-.0001) > 1e-12 || Dependent(.01, .01, 1) != .01 {
		t.Fatal("dependencies")
	}
}
func TestSearch(t *testing.T) {
	c := DefaultCosts()
	var p []*Path
	for _, n := range []float64{10, 200, 3000, 50} {
		p = append(p, Seq(Relation{"t", n, n / 10}, 1, 0, c))
	}
	a, b := Brute(p, 100, c), Dynamic(p, 100, c)
	if math.Abs(a.Plan.Total-b.Plan.Total) > 1e-8 {
		t.Fatalf("brute=%v dp=%v", a.Plan.Total, b.Plan.Total)
	}
	g := Genetic(p, 100, c, 42, 20, 20)
	if g.Plan.Total < a.Plan.Total-1e-8 {
		t.Fatal("genetic below exhaustive")
	}
	if Genetic(p, 100, c, 42, 20, 20).Plan.Total != g.Plan.Total {
		t.Fatal("seed")
	}
}
func TestCache(t *testing.T) {
	if !ChooseCustom(4, 100, 10) || ChooseCustom(5, 100, 90) || !ChooseCustom(5, 100, 100) {
		t.Fatal("cache")
	}
}
