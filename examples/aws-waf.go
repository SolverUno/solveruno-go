//go:build ignore

// Solve AWS WAF with the solver.uno Go SDK.
//
//	SOLVER_UNO_KEY=uno_test_... go run examples/aws-waf.go
//
// Parameters: https://solver.uno/en/captcha/aws-waf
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

	task, err := client.Solve(context.Background(), solveruno.AwsWaf{
		WebsiteURL: "https://example.com/login",
		WebsiteKey: "AQIDAHjcYuXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX",
		IV:         "CgAFRjIwXXXXXXXX",
		Context:    "zPT0jOl1XXXXXXXXXXXXXXXXXXXXXXXX",
	}, nil)
	if err != nil {
		fail(err)
	}

	fmt.Println("task:", task.ID, task.Status)
	fmt.Println("aws-waf-token:", task.Solution.Cookie())
	fmt.Println("user agent:", task.Solution.UserAgent())
	if token := task.Solution.Token(); token != "" {
		fmt.Println("sandbox token:", token)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
