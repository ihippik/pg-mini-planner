package main

import (
	"fmt"
	"github.com/ihippik/pg-mini-planner/planner"
)
func main() {
	c := planner.DefaultCosts()
	var base []*planner.Path
	for i,k := range []float64{100,1000,10000,200,300,500} {
		base=append(base,planner.Seq(planner.Relation{Name:fmt.Sprintf("t%d",i),Rows:k,Pages:k/10},1,0,c))
	}
	r0 := planner.Brute(base,1000,c)
	fmt.Printf("brute: evaluated=%d\n",r0.Evaluated)
	fmt.Print(r0.Plan.Explain(""))
	r1 := planner.Dynamic(base,1000,c)
	fmt.Printf("dynamic: evaluated=%d\n",r1.Evaluated)
	fmt.Print(r1.Plan.Explain(""))
	r2 := planner.Genetic(base,1000,c,42,24,20)
	fmt.Printf("genetic: evaluated=%d\n",r2.Evaluated)
	fmt.Print(r2.Plan.Explain(""))
}
