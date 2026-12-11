//go:build ignore

// Solve reCAPTCHA v3 with the solver.uno Go SDK.
//
//	SOLVER_UNO_KEY=uno_test_... go run examples/recaptcha-v3.go
//
// Parameters: https://solver.uno/en/captcha/recaptcha-v3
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

	task, err := client.Solve(context.Background(), solveruno.RecaptchaV3{
		WebsiteURL: "https://example.com/login",
		WebsiteKey: "6LcXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX",
		PageAction: "login",
	}, nil)
	if err != nil {
		fail(err)
	}

	fmt.Println("task:", task.ID, task.Status)
	fmt.Println("token:", task.Solution.Token())
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
