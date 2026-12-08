package main

import (
	"fmt"
	"github.com/ihippik/pg-mini-planner/planner"
)
func main() {
	r := planner.Relation{Name:"users",Rows:1e6,Pages:10000}
	c := planner.DefaultCosts()
	a,b := planner.Seq(r,.001,1,c),planner.Index(r,.001,c)
	fmt.Print(a.Explain(""),b.Explain(""))
	fmt.Print("Winner: ",planner.Cheapest(a,b).Explain(""))
}
