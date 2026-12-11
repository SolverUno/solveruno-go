//go:build ignore

// Solve GeeTest v3 with the solver.uno Go SDK.
//
//	SOLVER_UNO_KEY=uno_test_... go run examples/geetest-v3.go
//
// Parameters: https://solver.uno/en/captcha/geetest-v3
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
		fail(err)
	}

	task, err := client.Solve(context.Background(), solveruno.GeetestV3{
		WebsiteURL: "https://example.com/login",
		GT:         "022397c99c9f646f6477822485f30404",
		Challenge:  "a66f31a53a4ab5e4b0e5e7e5b8d1e4c2",
	}, nil)
	if err != nil {
		fail(err)
	}

	fmt.Println("task:", task.ID, task.Status)
	fmt.Println("challenge:", task.Solution.Challenge())
	fmt.Println("validate:", task.Solution.Validate())
	fmt.Println("seccode:", task.Solution.Seccode())
	if token := task.Solution.Token(); token != "" {
		fmt.Println("sandbox token:", token)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
