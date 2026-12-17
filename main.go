package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func fmtHour(h float64) string {
	total := int(h*60 + 0.5)
	return fmt.Sprintf("%02d:%02d", total/60, total%60)
}

func printReport(r Report, lang string) {
	titles := map[string]string{
		"en": "ARA 1220 — Delivery Manager (demo, 2026-12-17)",
		"pt": "ARA 1220 — Gestor de Entregas (demo, 2026-12-17)",
		"es": "ARA 1220 — Gestor de Entregas (demo, 2026-12-17)",
	}
	labels := map[string][6]string{
		"en": {"total", "delivered", "pending", "failed", "on time", "avg delay"},
		"pt": {"total", "entregues", "pendentes", "falhas", "no prazo", "atraso médio"},
		"es": {"total", "entregadas", "pendientes", "fallidas", "a tiempo", "retraso medio"},
	}
	l := labels[lang]
	fmt.Println(titles[lang])
	for _, it := range r.Timeline {
		delivered := "--:--"
		if it.DeliveredHour != nil {
			delivered = fmtHour(*it.DeliveredHour)
		}
		fmt.Printf("- %s %-6s %-9s promised %s delivered %s attempts %d delay %.2f h\n",
			it.ID, it.Zone, it.Status, fmtHour(it.PromisedHour), delivered, it.Attempts, it.DelayHours)
	}
	fmt.Printf("%s %d · %s %d · %s %d · %s %d · %s %.2f%% · %s %.2f h · avg attempts %.2f\n",
		l[0], r.Total, l[1], r.Delivered, l[2], r.Pending, l[3], r.Failed,
		l[4], r.OnTimePct, l[5], r.AvgDelayHours, r.AvgAttempts)
	for _, z := range r.Zones {
		fmt.Printf("zone %-6s %s %d · %s %d · %s %.2f%% · %s %.2f h · avg attempts %.2f\n",
			z.Zone, l[0], z.Total, l[1], z.Delivered, l[4], z.OnTimePct, l[5], z.AvgDelayHours, z.AvgAttempts)
	}
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			if args[i+1] == "pt" || args[i+1] == "es" {
				return args[i+1]
			}
		}
	}
	return "en"
}

func positional(args []string) []string {
	out := []string{}
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" {
			i++
			continue
		}
		out = append(out, args[i])
	}
	return out
}

func main() {
	args := positional(os.Args[1:])
	lang := langArg(os.Args[1:])
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1220 1.0.0")
	case "demo":
		r, err := BuildReport(DemoDeliveries())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printReport(r, lang)
	case "report", "relatorio":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1220 report exemplo/entregas.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req reportRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		r, err := BuildReport(req.Deliveries)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printReport(r, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoDeliveries())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | report <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
