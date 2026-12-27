package cpsat_test

import (
	"context"
	"fmt"

	"github.com/egoisutolabs/cpsatgo/cpsat"
)

// Three choices cost 25, 17 and 25. The third uses up both items that the first
// two use up separately, and each item must be used exactly once.
func Example() {
	model := cpsat.NewModel()
	first, second, both := model.AddBool(), model.AddBool(), model.AddBool()

	model.AddEqual([]cpsat.Term{first.Times(1), both.Times(1)}, 1)
	model.AddEqual([]cpsat.Term{second.Times(1), both.Times(1)}, 1)
	model.Minimize([]cpsat.Term{first.Times(25), second.Times(17), both.Times(25)})

	result, err := model.Solve(context.Background(), cpsat.DefaultOptions())
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(result.Status(), result.Total())
	for _, v := range []cpsat.Var{first, second, both} {
		value, _ := result.Value(v)
		fmt.Print(value, " ")
	}
	// Output:
	// Optimal 25
	// 0 0 1
}
