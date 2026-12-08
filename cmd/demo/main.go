package main

import (
	"fmt"
	"github.com/ihippik/pg-mini-planner/planner"
)
func main() {
	r := planner.Relation{Name:"users",Rows:1e6,Pages:10000}
	s := (planner.Stats{Distinct:100,MCV:map[int]float64{42:.8}}).Eq(42)
	c:=planner.DefaultCosts()
	fmt.Print(planner.Cheapest(planner.Seq(r,s,1,c),planner.Index(r,s,c)).Explain(""))
}
