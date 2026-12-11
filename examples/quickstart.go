//go:build ignore

// Quick start: solve a Cloudflare Turnstile in the free sandbox and print the token.
//
//	export SOLVER_UNO_KEY=uno_test_...
//	go run examples/quickstart.go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/SolverUno/solveruno-go"
)

func main() {
	if os.Getenv("SOLVER_UNO_KEY") == "" {
		fmt.Fprintln(os.Stderr, "Set SOLVER_UNO_KEY to your solver.uno API key (a uno_test_ key uses the free sandbox).")
		os.Exit(1)
	}
	client, err := solveruno.NewClient()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	task, err := client.Solve(context.Background(), solveruno.Turnstile{
		WebsiteURL: "https://example.com/login",
		WebsiteKey: "0x4AAAAAAAXXXXXXXXXXXXXX",
	}, nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(task.Solution.Token())
}
