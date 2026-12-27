// Work on a hard problem for one second, starting from a known answer, and see
// how good the best answer so far is.
package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/egoisutolabs/cpsatgo/cpsat"
)

func main() {
	// Choose the cheapest sites so that each customer has two within reach.
	const customers, sites = 300, 150
	random := rand.New(rand.NewSource(1))
	model := cpsat.NewModel()
	open := make([]cpsat.Var, sites)
	var total []cpsat.Term
	var allOpen int64
	for s := range open {
		cost := int64(random.Intn(900) + 100)
		open[s] = model.AddBool()
		model.SuggestValue(open[s], 1) // opening every site is a valid start
		total = append(total, open[s].Times(cost))
		allOpen += cost
	}
	inReach := make([][]cpsat.Var, customers)
	for c := range inReach {
		var sum []cpsat.Term
		for _, s := range random.Perm(sites)[:12] {
			inReach[c] = append(inReach[c], open[s])
			sum = append(sum, open[s].Times(1))
		}
		model.AddAtLeast(sum, 2)
	}
	model.Minimize(total)

	result, err := model.Solve(context.Background(), cpsat.Options{TimeLimit: time.Second})
	if err != nil {
		log.Fatal(err)
	}
	bound, ok := result.Bound()
	if !ok {
		log.Fatal("no answer in time: ", result.Status())
	}
	fmt.Println(result.Status(), "cost", result.Total(), "instead of", allOpen)
	fmt.Println("no answer can cost less than", bound)

	for c, near := range inReach {
		var count int64
		for _, v := range near {
			value, _ := result.Value(v)
			count += value
		}
		if count < 2 {
			log.Fatalf("customer %d has %d sites", c, count)
		}
	}
	if bound > result.Total() || result.Total() > allOpen {
		log.Fatal("the cost is outside its limits")
	}
}
