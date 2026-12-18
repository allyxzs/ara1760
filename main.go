package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func printReport(r Report) {
	parts := []string{}
	for _, m := range r.Metrics {
		parts = append(parts, m.K+"="+m.V)
	}
	fmt.Printf("ARA 1760 Brazilian Jiu-Jitsu Planner | %s\n", strings.Join(parts, " | "))
	for i, row := range r.Rows {
		fmt.Printf("%2d. %-28s %s\n", i+1, row.K, row.V)
	}
	for _, note := range r.Notes {
		fmt.Println("note:", note)
	}
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: ara1760 <demo|plan <file.json>|grafico [out.svg]|serve|--version>")
		os.Exit(1)
	}
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara1760 1.0.0")
	case "demo":
		printReport(Analyze(DemoInput()))
	case "plan":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1760 plan <file.json>")
			os.Exit(1)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printReport(Analyze(in))
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Println("wrote", args[1])
		} else {
			fmt.Print(GraficoSVG())
		}
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1760 <demo|plan <file.json>|grafico [out.svg]|serve|--version>")
		os.Exit(1)
	}
}
