package main

import "testing"

func TestDemoDeterministic(t *testing.T) {
	a, b := Analyze(DemoInput()), Analyze(DemoInput())
	if len(a.Rows) == 0 || len(a.Rows) != len(b.Rows) || a.Metrics[0].V != b.Metrics[0].V {
		t.Fatalf("demo not deterministic: %+v vs %+v", a.Metrics, b.Metrics)
	}
	if len(a.Metrics) != 4 || len(a.Notes) == 0 || len(a.HeroValues) != len(a.Rows) {
		t.Fatalf("shape metrics=%d notes=%d hero=%d rows=%d", len(a.Metrics), len(a.Notes), len(a.HeroValues), len(a.Rows))
	}
}

func TestClamps(t *testing.T) {
	r := Analyze(ExtremeInput())
	if len(r.Rows) == 0 {
		t.Fatal("extreme input produced no rows")
	}
	for _, v := range r.HeroValues {
		if v < 0 {
			t.Fatalf("negative hero value %d", v)
		}
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG() != GraficoSVG() {
		t.Fatal("grafico not deterministic")
	}
}

func TestEscapesGuaranteed(t *testing.T) {
	for _, goal := range []string{"sweep", "submission", "escape", "control"} {
		r := Analyze(Input{Belt: 1, Minutes: 45, Guard: "closed", Goal: goal})
		esc := 0
		for _, m := range r.Metrics {
			if m.K == "escapes" && m.V >= "2" {
				esc = 2
			}
		}
		if esc < 2 {
			t.Fatalf("goal %s escapes metric %v", goal, r.Metrics)
		}
		if r.Rows[1].K != "pos_closed_guard" {
			t.Fatalf("plan should start from guard, got %s", r.Rows[1].K)
		}
	}
}
