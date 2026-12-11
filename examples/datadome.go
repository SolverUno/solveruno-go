//go:build ignore

// Solve DataDome with the solver.uno Go SDK.
//
//	SOLVER_UNO_KEY=uno_test_... go run examples/datadome.go
//
// Parameters: https://solver.uno/en/captcha/datadome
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

	task, err := client.Solve(context.Background(), solveruno.Datadome{
		WebsiteURL: "https://example.com/login",
		CaptchaURL: "https://geo.captcha-delivery.com/captcha/?initialCid=xxxxxxxx",
		Proxy:      "http://user:pass@203.0.113.10:8080",
		UserAgent:  "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Safari/537.36",
	}, nil)
	if err != nil {
		fail(err)
	}

	fmt.Println("task:", task.ID, task.Status)
	fmt.Println("datadome cookie:", task.Solution.Cookie())
	fmt.Println("user agent:", task.Solution.UserAgent())
	if token := task.Solution.Token(); token != "" {
		fmt.Println("sandbox token:", token)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
