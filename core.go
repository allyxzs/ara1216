package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Stage is one logistics step supplied by the user. All hours are hours,
// volume/capacity share the same unit (orders, pallets, tonnes...),
// delayRate is a fraction in [0,1] and cost is in the user's currency.
type Stage struct {
	ID        string  `json:"id"`
	Stage     string  `json:"stage"`
	WaitH     float64 `json:"waitH"`
	TransitH  float64 `json:"transitH"`
	Volume    float64 `json:"volume"`
	Capacity  float64 `json:"capacity"`
	DelayRate float64 `json:"delayRate"`
	Cost      float64 `json:"cost"`
}

// Report is the diagnosis of a single stage.
type Report struct {
	Order           int     `json:"order"` // position in the input flow (0-based)
	ID              string  `json:"id"`
	Stage           string  `json:"stage"`
	WaitH           float64 `json:"waitH"`
	TransitH        float64 `json:"transitH"`
	Volume          float64 `json:"volume"`
	Capacity        float64 `json:"capacity"`
	DelayRate       float64 `json:"delayRate"`
	Cost            float64 `json:"cost"`
	Utilization     float64 `json:"utilization"`       // volume/capacity, uncapped
	Score           float64 `json:"score"`             // bottleneck score 0-100
	Severity        string  `json:"severity"`          // critical|high|medium|low
	DominantFactor  string  `json:"dominant_factor"`   // capacity|schedule|handoff
	PotentialSavedH float64 `json:"potential_saved_h"` // waitH*score/100*0.5
	CapacityPoints  float64 `json:"capacity_points"`   // weighted contribution, of 45
	SchedulePoints  float64 `json:"schedule_points"`   // weighted contribution, of 30
	HandoffPoints   float64 `json:"handoff_points"`    // weighted contribution, of 25
}

// PlanItem is one improvement suggestion, keyed by factor so the UI and CLI
// can render it in EN/PT/ES.
type PlanItem struct {
	Stage    string `json:"stage"`
	Severity string `json:"severity"`
	Factor   string `json:"factor"`
	Action   string `json:"action"` // add_capacity|reschedule|fix_handoff|monitor
}

// Summary is the full diagnosis, stages ranked by bottleneck score.
type Summary struct {
	Count           int        `json:"count"`
	Stages          []Report   `json:"stages"`
	WorstStage      string     `json:"worst_stage"`
	WorstScore      float64    `json:"worst_score"`
	CriticalCount   int        `json:"critical_count"`
	HighCount       int        `json:"high_count"`
	TotalWaitH      float64    `json:"total_wait_h"`
	TotalTransitH   float64    `json:"total_transit_h"`
	TotalCost       float64    `json:"total_cost"`
	PotentialSavedH float64    `json:"potential_saved_h"`
	Plan            []PlanItem `json:"plan"`
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// BottleneckScore is the documented heuristic, 0-100:
// 45% utilization (volume/capacity capped at 1.2, normalized by 1.2),
// 30% waiting time (capped at 12h), 25% delay rate.
func BottleneckScore(s Stage) (score, capacityPts, schedulePts, handoffPts float64) {
	util := s.Volume / s.Capacity
	if util > 1.2 {
		util = 1.2
	}
	wait := s.WaitH
	if wait > 12 {
		wait = 12
	}
	delay := s.DelayRate
	if delay > 1 {
		delay = 1
	}
	capacityPts = 45 * util / 1.2
	schedulePts = 30 * wait / 12
	handoffPts = 25 * delay
	return capacityPts + schedulePts + handoffPts, capacityPts, schedulePts, handoffPts
}

// Severity bands: critical >=75, high >=55, medium >=35, otherwise low.
func Severity(score float64) string {
	switch {
	case score >= 75:
		return "critical"
	case score >= 55:
		return "high"
	case score >= 35:
		return "medium"
	default:
		return "low"
	}
}

// DominantFactor names the largest weighted contribution:
// capacity (utilization), schedule (waiting) or handoff (delays).
func DominantFactor(capacityPts, schedulePts, handoffPts float64) string {
	if capacityPts >= schedulePts && capacityPts >= handoffPts {
		return "capacity"
	}
	if schedulePts >= handoffPts {
		return "schedule"
	}
	return "handoff"
}

func actionFor(severity, factor string) string {
	if severity == "low" {
		return "monitor"
	}
	switch factor {
	case "capacity":
		return "add_capacity"
	case "schedule":
		return "reschedule"
	default:
		return "fix_handoff"
	}
}

func validate(s Stage) error {
	if strings.TrimSpace(s.Stage) == "" {
		return fmt.Errorf("stage name is required")
	}
	if s.Capacity <= 0 {
		return fmt.Errorf("stage %q: capacity must be > 0", s.Stage)
	}
	if s.Volume < 0 || s.WaitH < 0 || s.TransitH < 0 || s.Cost < 0 {
		return fmt.Errorf("stage %q: volume, waitH, transitH and cost must be >= 0", s.Stage)
	}
	if s.DelayRate < 0 || s.DelayRate > 1 {
		return fmt.Errorf("stage %q: delayRate must be between 0 and 1", s.Stage)
	}
	for _, v := range []float64{s.WaitH, s.TransitH, s.Volume, s.Capacity, s.DelayRate, s.Cost} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("stage %q: numbers must be finite", s.Stage)
		}
	}
	return nil
}

// Diagnose ranks stages by bottleneck score and builds the improvement plan.
func Diagnose(stages []Stage) (Summary, error) {
	if len(stages) == 0 {
		return Summary{}, fmt.Errorf("at least one stage is required")
	}
	sum := Summary{Count: len(stages)}
	for i, s := range stages {
		if err := validate(s); err != nil {
			return Summary{}, err
		}
		if s.ID == "" {
			s.ID = fmt.Sprintf("s%d", i+1)
		}
		score, cp, sp, hp := BottleneckScore(s)
		r := Report{
			Order: i,
			ID:    s.ID, Stage: s.Stage, WaitH: s.WaitH, TransitH: s.TransitH,
			Volume: s.Volume, Capacity: s.Capacity, DelayRate: s.DelayRate, Cost: s.Cost,
			Utilization:     round2(s.Volume / s.Capacity),
			Score:           round2(score),
			Severity:        Severity(score),
			DominantFactor:  DominantFactor(cp, sp, hp),
			PotentialSavedH: round2(s.WaitH * score / 100 * 0.5),
			CapacityPoints:  round2(cp),
			SchedulePoints:  round2(sp),
			HandoffPoints:   round2(hp),
		}
		sum.Stages = append(sum.Stages, r)
		sum.TotalWaitH += s.WaitH
		sum.TotalTransitH += s.TransitH
		sum.TotalCost += s.Cost
		sum.PotentialSavedH += r.PotentialSavedH
		switch r.Severity {
		case "critical":
			sum.CriticalCount++
		case "high":
			sum.HighCount++
		}
	}
	sort.SliceStable(sum.Stages, func(i, j int) bool { return sum.Stages[i].Score > sum.Stages[j].Score })
	sum.WorstStage = sum.Stages[0].Stage
	sum.WorstScore = sum.Stages[0].Score
	sum.TotalWaitH = round2(sum.TotalWaitH)
	sum.TotalTransitH = round2(sum.TotalTransitH)
	sum.TotalCost = round2(sum.TotalCost)
	sum.PotentialSavedH = round2(sum.PotentialSavedH)
	for _, r := range sum.Stages {
		sum.Plan = append(sum.Plan, PlanItem{
			Stage: r.Stage, Severity: r.Severity, Factor: r.DominantFactor,
			Action: actionFor(r.Severity, r.DominantFactor),
		})
	}
	return sum, nil
}

// DemoStages is the fixed fictional demo (reference date 2026-12-17).
func DemoStages() []Stage {
	return []Stage{
		{ID: "picking", Stage: "Picking", WaitH: 6.4, TransitH: 1.2, Volume: 520, Capacity: 1000, DelayRate: 0.12, Cost: 4200},
		{ID: "packing", Stage: "Packing", WaitH: 10.8, TransitH: 0.9, Volume: 640, Capacity: 1000, DelayRate: 0.16, Cost: 5100},
		{ID: "loading-dock", Stage: "Loading dock", WaitH: 7.5, TransitH: 0.6, Volume: 1180, Capacity: 1000, DelayRate: 0.32, Cost: 6800},
		{ID: "line-haul", Stage: "Line-haul", WaitH: 2.0, TransitH: 14.0, Volume: 360, Capacity: 900, DelayRate: 0.64, Cost: 18400},
		{ID: "last-mile", Stage: "Last mile", WaitH: 9.6, TransitH: 6.5, Volume: 1120, Capacity: 950, DelayRate: 0.41, Cost: 12900},
	}
}
