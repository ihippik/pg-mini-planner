package planner

import "testing"

func TestStage(t *testing.T) {
	r := Relation{Name:"users",Rows:1e6,Pages:10000}
	if Naive(r).Rows != 1e6 { t.Fatal("rows") }
}
