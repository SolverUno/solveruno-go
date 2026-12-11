//go:build ignore

// Solve Imperva (Incapsula) with the solver.uno Go SDK.
//
//	SOLVER_UNO_KEY=uno_test_... go run examples/imperva.go
//
// Parameters: https://solver.uno/en/captcha/imperva
//
// This type is listed as "soon": until it is enabled the API answers TYPE_DISABLED (403).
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

	task, err := client.Solve(context.Background(), solveruno.Imperva{
		WebsiteURL: "https://example.com/login",
		ScriptURL:  "https://example.com/_Incapsula_Resource?SWJIYLWA=XXXXXXXXXXXXXXXX",
		Cookies:    "visid_incap_XXXXXXX=XXXXXXXX; incap_ses_XXX_XXXXXXX=XXXXXXXX",
		Proxy:      "http://user:pass@203.0.113.10:8080",
	}, nil)
	if err != nil {
		fail(err)
	}

	fmt.Println("task:", task.ID, task.Status)
	fmt.Println("cookies:", task.Solution.Cookies())
	fmt.Println("user agent:", task.Solution.UserAgent())
	if token := task.Solution.Token(); token != "" {
		fmt.Println("sandbox token:", token)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
