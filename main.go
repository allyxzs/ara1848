package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const version = "1.0.0"

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}
func hasFlag(args []string, f string) bool {
	for _, a := range args {
		if a == f {
			return true
		}
	}
	return false
}
func titles() map[string]string {
	return map[string]string{
		"en": "ARA 1848 — Taxi and Rideshare Estimator (demo, 2026-12-18)",
		"pt": "ARA 1848 — Estimador de Táxi e Aplicativos (demo, 2026-12-18)",
		"es": "ARA 1848 — Estimador de Taxi y Viajes Compartidos (demo, 2026-12-18)",
	}
}
func emit(r Report, args []string) {
	if hasFlag(args, "--json") {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(r)
		return
	}
	printReport(r, titles()[langArg(args)])
}
func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1848", version)
	case "help", "--help", "-h":
		fmt.Println("commands: demo [--json] [--lang en|pt|es] | estimate <file.json> [--json] | grafico [out.svg] | serve | --version")
	case "demo":
		r, err := DemoReport()
		if err != nil {
			fail(err)
		}
		emit(r, args)
	case "estimate", "analyze":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1848 estimate exemplo/options.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fail(err)
		}
		r, err := ParseInput(raw)
		if err != nil {
			fail(err)
		}
		emit(r, args)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		r, err := DemoReport()
		if err != nil {
			fail(err)
		}
		if err := os.WriteFile(out, []byte(ChartSVG(r)), 0o644); err != nil {
			fail(err)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fail(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | estimate <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
