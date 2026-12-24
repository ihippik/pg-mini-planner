// Command demo illustrates the planner stages v0 through v9.
package main

import (
	"fmt"
	"os"

	"github.com/ihippik/pg-mini-planner/planner"
)

const (
	naiveDemo       = "v0"
	seqDemo         = "v1"
	indexDemo       = "v2"
	statsDemo       = "v3"
	independentDemo = "v4"
	dependentDemo   = "v5"
	bruteDemo       = "v6"
	dynamicDemo     = "v7"
	geneticDemo     = "v8"
	cacheDemo       = "v9"
)

func main() {
	const (
		argCount = 2
		usage    = "usage: demo " + naiveDemo + "|" + seqDemo + "|" + indexDemo + "|" + statsDemo + "|" +
			independentDemo + "|" + dependentDemo + "|" + bruteDemo + "|" + dynamicDemo + "|" +
			geneticDemo + "|" + cacheDemo + "\n"
	)

	output := usage
	if len(os.Args) == argCount {
		output = run(os.Args[1])
	}

	_, err := os.Stdout.WriteString(output)
	if err != nil {
		os.Exit(1)
	}
}

func run(version string) string {
	const (
		rareSelectivity = .001
		actualRows      = 10000
		commonFrequency = .8
		distinctValues  = 100
		commonValue     = 42
		userCount       = 1e6
		userPages       = 10000
		frequency       = .01
	)

	costs := planner.DefaultCosts()
	users := planner.Relation{Name: "users", Rows: userCount, Pages: userPages}

	switch version {
	case naiveDemo:
		return planner.Naive(users).Explain("")
	case seqDemo:
		return planner.Seq(users, 1, 0, costs).Explain("")
	case indexDemo, statsDemo:
		selectivity := rareSelectivity

		if version == statsDemo {
			stats := planner.Stats{
				Distinct: distinctValues,
				NullFrac: 0,
				MCV:      map[int]float64{commonValue: commonFrequency},
			}
			selectivity = stats.Eq(commonValue)
		}

		seq := planner.Seq(users, selectivity, 1, costs)
		index := planner.Index(users, selectivity, costs)

		return seq.Explain("") + index.Explain("") + "Winner:\n" + planner.Cheapest(seq, index).Explain("")
	case independentDemo, dependentDemo:
		selectivity := planner.Independent(frequency, frequency)
		if version == dependentDemo {
			selectivity = planner.Dependent(frequency, frequency, 1)
		}

		return fmt.Sprintf("estimated=%.0f actual=%d\n", users.Rows*selectivity, actualRows)
	case bruteDemo, dynamicDemo, geneticDemo:
		result := search(version, costs)

		return fmt.Sprintf("evaluated: %d\n%s", result.Evaluated, result.Plan.Explain(""))
	case cacheDemo:
		const (
			early   = 2
			later   = 5
			average = 100
			generic = 90
		)

		return fmt.Sprintf("custom before five: %t\ncustom after five: %t\n",
			planner.ChooseCustom(early, average, generic), planner.ChooseCustom(later, average, generic))
	default:
		return "unknown version\n"
	}
}

func search(version string, costs planner.Costs) planner.Result {
	const (
		rowsPerPage = 10
		distinct    = 1000
		seed        = 42
		population  = 24
		generations = 20
	)

	sizes := []float64{100, 1000, 10000, 200, 300, 500}

	base := make([]*planner.Path, len(sizes))

	for i, n := range sizes {
		table := planner.Relation{Name: fmt.Sprintf("t%d", i), Rows: n, Pages: n / rowsPerPage}
		base[i] = planner.Seq(table, 1, 0, costs)
	}

	switch version {
	case bruteDemo:
		return planner.Brute(base, distinct, costs)
	case dynamicDemo:
		return planner.Dynamic(base, distinct, costs)
	default:
		return planner.Genetic(base, distinct, costs, seed, population, generations)
	}
}
