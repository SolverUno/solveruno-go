//go:build ignore

// Solve GeeTest v4 with the solver.uno Go SDK.
//
//	SOLVER_UNO_KEY=uno_test_... go run examples/geetest-v4.go
//
// Parameters: https://solver.uno/en/captcha/geetest-v4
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

	task, err := client.Solve(context.Background(), solveruno.GeetestV4{
		WebsiteURL: "https://example.com/login",
		CaptchaID:  "e392e1d7fd421dc63325744d5a2b9c73",
	}, nil)
	if err != nil {
		fail(err)
	}

	fmt.Println("task:", task.ID, task.Status)
	fmt.Println("captcha_id:", task.Solution.CaptchaID())
	fmt.Println("lot_number:", task.Solution.LotNumber())
	fmt.Println("pass_token:", task.Solution.PassToken())
	fmt.Println("gen_time:", task.Solution.GenTime())
	fmt.Println("captcha_output:", task.Solution.CaptchaOutput())
	if token := task.Solution.Token(); token != "" {
		fmt.Println("sandbox token:", token)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
