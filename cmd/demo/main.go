package main

import (
	"fmt"
	"github.com/ihippik/pg-mini-planner/planner"
)
func main() {
	r := planner.Relation{Name:"users",Rows:1e6,Pages:10000}
	fmt.Print(planner.Seq(r,1,0,planner.DefaultCosts()).Explain(""))
}
