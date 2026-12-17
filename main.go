package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

var cliText = map[string]map[string]string{
	"en": {"title": "ARA 1216 — Logistics Consultant (demo, 2026-12-17)", "score": "score", "wait": "wait", "util": "util", "delays": "delays", "factor": "factor", "save": "could save", "plan": "Improvement plan", "totals": "worst %s (%.1f) · total wait %.1f h · transit %.1f h · cost %.0f · potential saving %.2f h · %d critical, %d high",
		"critical": "critical", "high": "high", "medium": "medium", "low": "low",
		"capacity": "capacity", "schedule": "schedule", "handoff": "handoff",
		"add_capacity": "add capacity or split volume (extra shift, dock, vehicle or partner)",
		"reschedule":   "reschedule arrivals/departures and stagger cut-off times to cut waiting",
		"fix_handoff":  "fix the handoff (checklists, scan discipline, SLA with the next stage)",
		"monitor":      "healthy for now — keep monitoring"},
	"pt": {"title": "ARA 1216 — Consultor de Logística (demo, 2026-12-17)", "score": "score", "wait": "espera", "util": "uso", "delays": "atrasos", "factor": "fator", "save": "pode economizar", "plan": "Plano de melhoria", "totals": "pior %s (%.1f) · espera total %.1f h · trânsito %.1f h · custo %.0f · economia potencial %.2f h · %d críticos, %d altos",
		"critical": "crítico", "high": "alto", "medium": "médio", "low": "baixo",
		"capacity": "capacidade", "schedule": "agenda", "handoff": "passagem",
		"add_capacity": "adicione capacidade ou divida o volume (turno extra, doca, veículo ou parceiro)",
		"reschedule":   "reagende chegadas/partidas e escalone os cortes para reduzir a espera",
		"fix_handoff":  "corrija a passagem (checklists, disciplina de leitura, SLA com a próxima etapa)",
		"monitor":      "saudável por enquanto — continue monitorando"},
	"es": {"title": "ARA 1216 — Consultor de Logística (demo, 2026-12-17)", "score": "score", "wait": "espera", "util": "uso", "delays": "retrasos", "factor": "factor", "save": "podría ahorrar", "plan": "Plan de mejora", "totals": "peor %s (%.1f) · espera total %.1f h · tránsito %.1f h · coste %.0f · ahorro potencial %.2f h · %d críticos, %d altos",
		"critical": "crítico", "high": "alto", "medium": "medio", "low": "bajo",
		"capacity": "capacidad", "schedule": "horario", "handoff": "entrega",
		"add_capacity": "añade capacidad o divide el volumen (turno extra, muelle, vehículo o socio)",
		"reschedule":   "reprograma llegadas/salidas y escalona los cortes para reducir la espera",
		"fix_handoff":  "corrige la entrega (listas de control, disciplina de escaneo, SLA con la siguiente etapa)",
		"monitor":      "saludable por ahora — sigue monitoreando"},
}

func printSummary(s Summary, lang string) {
	t := cliText[lang]
	fmt.Println(t["title"])
	for _, r := range s.Stages {
		fmt.Printf("- %-14s %s %5.1f  %-8s %s %4.1f h  %s %4.0f%%  %s %3.0f%%  %s %s  %s %.2f h\n",
			r.Stage, t["score"], r.Score, t[r.Severity], t["wait"], r.WaitH,
			t["util"], r.Utilization*100, t["delays"], r.DelayRate*100,
			t["factor"], t[r.DominantFactor], t["save"], r.PotentialSavedH)
	}
	fmt.Printf(t["totals"]+"\n", s.WorstStage, s.WorstScore, s.TotalWaitH, s.TotalTransitH, s.TotalCost, s.PotentialSavedH, s.CriticalCount, s.HighCount)
	fmt.Println(t["plan"] + ":")
	for _, p := range s.Plan {
		fmt.Printf("  * %s [%s/%s] %s\n", p.Stage, t[p.Severity], t[p.Factor], t[p.Action])
	}
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es" || args[i+1] == "en") {
			return args[i+1]
		}
		if strings.HasPrefix(a, "--lang=") {
			if v := strings.TrimPrefix(a, "--lang="); v == "pt" || v == "es" || v == "en" {
				return v
			}
		}
	}
	return "en"
}

func hasFlag(args []string, flag string) bool {
	for _, a := range args {
		if a == flag {
			return true
		}
	}
	return false
}

func emit(s Summary, lang string, asJSON bool) {
	if asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(s)
		return
	}
	printSummary(s, lang)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1216 1.0.0")
	case "demo":
		s, err := Diagnose(DemoStages())
		if err != nil {
			fail(err)
		}
		emit(s, lang, hasFlag(args, "--json"))
	case "diagnose", "diagnosticar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1216 diagnose exemplo/etapas.json [--json] [--lang en|pt|es]")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fail(err)
		}
		stages, err := parseStages(raw)
		if err != nil {
			fail(err)
		}
		s, err := Diagnose(stages)
		if err != nil {
			fail(err)
		}
		emit(s, lang, hasFlag(args, "--json"))
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoStages())), 0o644); err != nil {
			fail(err)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fail(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo [--json] | diagnose <file.json> [--json] | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
