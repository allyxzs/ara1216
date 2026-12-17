package main

import (
	"math"
	"strings"
	"testing"
)

func close(a, b float64) bool { return math.Abs(a-b) < 0.011 }

func TestScoreFormula(t *testing.T) {
	// util 0.82 -> 45*0.82/1.2=30.75; wait 2.5 -> 30*2.5/12=6.25; delay .08 -> 2
	score, cp, sp, hp := BottleneckScore(Stage{Stage: "Picking", WaitH: 2.5, Volume: 820, Capacity: 1000, DelayRate: 0.08})
	if !close(score, 39.0) || !close(cp, 30.75) || !close(sp, 6.25) || !close(hp, 2.0) {
		t.Fatalf("score=%v cp=%v sp=%v hp=%v", score, cp, sp, hp)
	}
}

func TestScoreCaps(t *testing.T) {
	// utilization capped at 1.2 and wait capped at 12h: max score is 100
	score, cp, sp, hp := BottleneckScore(Stage{Stage: "X", WaitH: 99, Volume: 5000, Capacity: 1000, DelayRate: 1})
	if !close(score, 100) || !close(cp, 45) || !close(sp, 30) || !close(hp, 25) {
		t.Fatalf("capped score=%v %v %v %v", score, cp, sp, hp)
	}
	zero, _, _, _ := BottleneckScore(Stage{Stage: "X", Capacity: 10})
	if zero != 0 {
		t.Fatalf("zero score=%v", zero)
	}
}

func TestSeverityBoundaries(t *testing.T) {
	cases := map[float64]string{100: "critical", 75: "critical", 74.9: "high", 55: "high", 54.9: "medium", 35: "medium", 34.9: "low", 0: "low"}
	for score, want := range cases {
		if got := Severity(score); got != want {
			t.Fatalf("Severity(%v)=%s want %s", score, got, want)
		}
	}
}

func TestDominantFactor(t *testing.T) {
	if DominantFactor(40, 10, 5) != "capacity" || DominantFactor(10, 28, 5) != "schedule" || DominantFactor(10, 5, 24) != "handoff" {
		t.Fatal("dominant factor mismatch")
	}
}

func TestDemoDiagnosis(t *testing.T) {
	s, err := Diagnose(DemoStages())
	if err != nil {
		t.Fatal(err)
	}
	if s.Count != 5 || s.WorstStage != "Last mile" || !close(s.WorstScore, 78.46) {
		t.Fatalf("demo worst: %+v", s)
	}
	if s.Stages[0].Severity != "critical" || s.CriticalCount != 1 || s.HighCount != 2 {
		t.Fatalf("severities: %+v", s.Stages)
	}
	// ranking descending, plan aligned with ranking
	for i := 1; i < len(s.Stages); i++ {
		if s.Stages[i-1].Score < s.Stages[i].Score {
			t.Fatal("ranking not descending")
		}
	}
	if len(s.Plan) != 5 || s.Plan[0].Stage != "Last mile" || s.Plan[0].Action != "add_capacity" {
		t.Fatalf("plan: %+v", s.Plan)
	}
	// dominant factors vary across the demo: schedule for Packing, handoff for Line-haul
	if s.Plan[2].Stage != "Packing" || s.Plan[2].Action != "reschedule" || s.Plan[4].Stage != "Line-haul" || s.Plan[4].Action != "fix_handoff" {
		t.Fatalf("plan variety: %+v", s.Plan)
	}
	// totals: wait 6.4+10.8+7.5+2.0+9.6=36.3; cost sum 47400
	if !close(s.TotalWaitH, 36.3) || !close(s.TotalCost, 47400) || !close(s.TotalTransitH, 23.2) {
		t.Fatalf("totals wait=%v cost=%v transit=%v", s.TotalWaitH, s.TotalCost, s.TotalTransitH)
	}
	// potential saved for Last mile: 9.6*78.46/100*0.5 = 3.77
	if !close(s.Stages[0].PotentialSavedH, 3.77) {
		t.Fatalf("saved=%v", s.Stages[0].PotentialSavedH)
	}
	// input order preserved for the route view
	if s.Stages[0].Order != 4 {
		t.Fatalf("order=%d", s.Stages[0].Order)
	}
}

func TestValidation(t *testing.T) {
	bad := [][]Stage{
		{},
		{{Stage: "", Capacity: 10}},
		{{Stage: "X", Capacity: 0}},
		{{Stage: "X", Capacity: 10, Volume: -1}},
		{{Stage: "X", Capacity: 10, WaitH: -1}},
		{{Stage: "X", Capacity: 10, DelayRate: 1.5}},
		{{Stage: "X", Capacity: 10, DelayRate: -0.1}},
		{{Stage: "X", Capacity: 10, Cost: -5}},
	}
	for i, stages := range bad {
		if _, err := Diagnose(stages); err == nil {
			t.Fatalf("case %d should fail", i)
		}
	}
}

func TestLowStageMonitors(t *testing.T) {
	s, err := Diagnose([]Stage{{Stage: "Calm", WaitH: 0.5, Volume: 100, Capacity: 1000, DelayRate: 0.01}})
	if err != nil {
		t.Fatal(err)
	}
	if s.Stages[0].Severity != "low" || s.Plan[0].Action != "monitor" || s.Stages[0].ID != "s1" {
		t.Fatalf("%+v %+v", s.Stages[0], s.Plan[0])
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoStages()), ChartSVG(DemoStages())
	if a != b || !strings.Contains(a, "Last mile") || !strings.Contains(a, "critical 75") || !strings.Contains(a, "#fb7185") {
		t.Fatal("chart not deterministic or missing content")
	}
}
