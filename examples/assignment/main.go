// Give each task to one worker, with no more than one task per worker.
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/egoisutolabs/cpsatgo/cpsat"
)

func main() {
	cost := [][]int64{ // cost[worker][task]
		{90, 80, 75, 70},
		{35, 85, 55, 65},
		{125, 95, 90, 95},
		{45, 110, 95, 115},
		{50, 100, 90, 100},
	}
	workers, tasks := len(cost), len(cost[0])

	model := cpsat.NewModel()
	does := make([][]cpsat.Var, workers)
	var total []cpsat.Term
	for w := range workers {
		does[w] = make([]cpsat.Var, tasks)
		for t := range tasks {
			does[w][t] = model.AddBool()
			total = append(total, does[w][t].Times(cost[w][t]))
		}
		model.AddAtMostOne(does[w]...)
	}
	for t := range tasks {
		var who []cpsat.Term
		for w := range workers {
			who = append(who, does[w][t].Times(1))
		}
		model.AddEqual(who, 1)
	}
	model.Minimize(total)

	result, err := model.Solve(context.Background(), cpsat.DefaultOptions())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result.Status(), "cost", result.Total())
	for w := range workers {
		for t := range tasks {
			if yes, _ := result.Value(does[w][t]); yes == 1 {
				fmt.Printf("worker %d does task %d (cost %d)\n", w, t, cost[w][t])
			}
		}
	}

	if result.Status() != cpsat.Optimal || result.Total() != 265 {
		log.Fatal("want Optimal 265")
	}
}
