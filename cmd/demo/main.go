package main

import (
	"fmt"
	"github.com/ihippik/pg-mini-planner/planner"
)
func main() {
	r := planner.Relation{Name:"users",Rows:1e6,Pages:10000}
	fmt.Printf("estimated=%.0f actual=10000\n",r.Rows*planner.Independent(.01,.01))
}
