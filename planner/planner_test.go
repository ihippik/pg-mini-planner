package planner

import "testing"

func TestStage(t *testing.T) {
	r := Relation{Name:"users",Rows:1e6,Pages:10000}
	if Naive(r).Rows != 1e6 { t.Fatal("rows") }
	if Seq(r,1,1,DefaultCosts()).Total != 22500 { t.Fatal("cost") }
	if Cheapest(Seq(r,.001,1,DefaultCosts()),Index(r,.001,DefaultCosts())).Name != "Index Scan on users" { t.Fatal("choice") }
	if (Stats{Distinct:100,MCV:map[int]float64{42:.8}}).Eq(42) != .8 { t.Fatal("MCV") }
	if Independent(.5,.5) != .25 { t.Fatal("independence") }
	if Dependent(.01,.01,1) != .01 { t.Fatal("dependency") }
	base:=[]*Path{Seq(r,.001,1,DefaultCosts()),Seq(r,.002,1,DefaultCosts())}
	a:=Brute(base,1000,DefaultCosts())
	if a.Plan==nil || a.Evaluated!=2 {t.Fatal("brute")}
	if Dynamic(base,1000,DefaultCosts()).Plan.Total!=a.Plan.Total {t.Fatal("dynamic")}
	if Genetic(base,1000,DefaultCosts(),42,20,20).Plan==nil {t.Fatal("genetic")}
}
