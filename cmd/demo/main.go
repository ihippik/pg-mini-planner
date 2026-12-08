package main

import (
	"fmt"
	"github.com/ihippik/pg-mini-planner/planner"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("usage: demo v0|v1|v2|v3|v4|v5|v6|v7|v8|v9")
		return
	}
	c := planner.DefaultCosts()
	r := planner.Relation{Name: "users", Rows: 1e6, Pages: 10000}
	show := func(p *planner.Path) { fmt.Print(p.Explain("")) }
	switch os.Args[1] {
	case "v0":
		show(planner.Naive(r))
	case "v1":
		show(planner.Seq(r, 1, 0, c))
	case "v2", "v3":
		s := .001
		if os.Args[1] == "v3" {
			s = (planner.Stats{Distinct: 100, MCV: map[int]float64{42: .8}}).Eq(42)
		}
		a, b := planner.Seq(r, s, 1, c), planner.Index(r, s, c)
		show(a)
		show(b)
		fmt.Println("Winner:")
		show(planner.Cheapest(a, b))
	case "v4", "v5":
		s := planner.Independent(.01, .01)
		if os.Args[1] == "v5" {
			s = planner.Dependent(.01, .01, 1)
		}
		fmt.Printf("estimated=%.0f actual=10000\n", r.Rows*s)
	case "v6", "v7", "v8":
		var base []*planner.Path
		for i, n := range []float64{100, 1000, 10000, 200, 300, 500} {
			base = append(base, planner.Seq(planner.Relation{Name: fmt.Sprintf("t%d", i), Rows: n, Pages: n / 10}, 1, 0, c))
		}
		var result planner.Result
		switch os.Args[1] {
		case "v6":
			result = planner.Brute(base, 1000, c)
		case "v7":
			result = planner.Dynamic(base, 1000, c)
		case "v8":
			result = planner.Genetic(base, 1000, c, 42, 24, 20)
		}
		fmt.Println("evaluated:", result.Evaluated)
		show(result.Plan)
	case "v9":
		fmt.Println("custom before five:", planner.ChooseCustom(2, 100, 90))
		fmt.Println("custom after five:", planner.ChooseCustom(5, 100, 90))
	default:
		fmt.Println("unknown version")
	}
}
