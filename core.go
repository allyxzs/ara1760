// Brazilian jiu-jitsu planner core: position game plan by belt, preferred
// guard and goal, with drill-minute allocation and escape coverage.
package main

import (
	"fmt"
	"sort"
)

type Input struct {
	Belt    int    `json:"belt"`
	Minutes int    `json:"minutes"`
	Guard   string `json:"guard"`
	Goal    string `json:"goal"`
}

type KV struct{ K, V string }

type Report struct {
	Metrics    []KV
	Rows       []KV
	HeroValues []int
	HeroLabels []string
	Notes      []string
}

type position struct {
	Key, Cat, Guard string
	MinBelt         int
	Mins            int
	Value           int // control / threat score 1..10
}

var catalog = []position{
	{"pos_closed_guard", "guard", "closed", 1, 8, 7},
	{"pos_open_guard", "guard", "open", 1, 8, 6},
	{"pos_half_guard", "guard", "half", 2, 8, 6},
	{"pos_butterfly", "guard", "butterfly", 2, 7, 7},
	{"pos_de_la_riva", "guard", "open", 3, 7, 8},
	{"pos_x_guard", "guard", "open", 3, 6, 8},
	{"pos_side_control", "control", "", 1, 7, 8},
	{"pos_mount", "control", "", 1, 6, 9},
	{"pos_back_control", "control", "", 2, 7, 10},
	{"pos_knee_on_belly", "control", "", 2, 5, 7},
	{"pos_turtle", "escape", "", 1, 5, 5},
	{"pos_hip_escape", "escape", "", 1, 5, 6},
	{"pos_bridge_escape", "escape", "", 1, 5, 6},
	{"pos_guard_retention", "escape", "", 2, 6, 7},
	{"pos_triangle", "submission", "closed", 2, 6, 9},
	{"pos_armbar", "submission", "", 1, 6, 8},
	{"pos_rear_naked_choke", "submission", "", 2, 5, 10},
	{"pos_kimura", "submission", "half", 2, 6, 8},
	{"pos_scissor_sweep", "sweep", "closed", 1, 6, 7},
	{"pos_butterfly_sweep", "sweep", "butterfly", 2, 6, 8},
	{"pos_hip_bump_sweep", "sweep", "closed", 1, 5, 7},
	{"pos_old_school_sweep", "sweep", "half", 2, 6, 7},
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func DemoInput() Input { return Input{Belt: 2, Minutes: 60, Guard: "closed", Goal: "sweep"} }
func ExtremeInput() Input {
	return Input{Belt: 99, Minutes: 999, Guard: "nope", Goal: "nope"}
}

func Analyze(in Input) Report {
	belt := clamp(in.Belt, 1, 5)
	minutes := clamp(in.Minutes, 20, 120)
	guard := in.Guard
	if guard != "closed" && guard != "open" && guard != "half" && guard != "butterfly" {
		guard = "closed"
	}
	goal := in.Goal
	if goal != "sweep" && goal != "submission" && goal != "escape" && goal != "control" {
		goal = "sweep"
	}
	byKey := map[string]position{}
	for _, p := range catalog {
		byKey[p.Key] = p
	}
	startKey := map[string]string{
		"closed": "pos_closed_guard", "open": "pos_open_guard",
		"half": "pos_half_guard", "butterfly": "pos_butterfly",
	}[guard]
	type scored struct {
		p     position
		score int
	}
	var cands []scored
	for _, p := range catalog {
		if p.Key == startKey || p.MinBelt > belt {
			continue
		}
		score := p.Value * 3
		if p.Cat == goal {
			score += 45
		}
		if p.Guard == guard {
			score += 25
		}
		if p.Cat == "escape" {
			score += 15 // escapes are never optional
		}
		cands = append(cands, scored{p, score})
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].score != cands[j].score {
			return cands[i].score > cands[j].score
		}
		return cands[i].p.Key < cands[j].p.Key
	})
	budget := minutes - 7 // movement warm-up (5) + breathing cool-down (2)
	seq := []position{byKey[startKey]}
	budget -= seq[0].Mins
	escapes := 0
	// Guarantee two escapes before chasing the goal.
	for _, c := range cands {
		if escapes >= 2 {
			break
		}
		if c.p.Cat == "escape" && c.p.Mins <= budget {
			seq = append(seq, c.p)
			budget -= c.p.Mins
			escapes++
		}
	}
	used := map[string]bool{}
	for _, p := range seq {
		used[p.Key] = true
	}
	for _, c := range cands {
		if used[c.p.Key] || c.p.Mins > budget {
			continue
		}
		seq = append(seq, c.p)
		budget -= c.p.Mins
		if c.p.Cat == "escape" {
			escapes++
		}
	}
	rows := []KV{{"pos_warmup_movement", "5 min"}}
	hero := []int{5}
	labels := []string{"pos_warmup_movement"}
	usedMins, chain := 7, 0
	for _, p := range seq {
		rows = append(rows, KV{p.Key, fmt.Sprintf("%d min", p.Mins)})
		hero = append(hero, p.Value)
		labels = append(labels, p.Key)
		usedMins += p.Mins
		chain += p.Value
	}
	rows = append(rows, KV{"pos_breathing", "2 min"})
	hero = append(hero, 2)
	labels = append(labels, "pos_breathing")
	notes := []string{"note_tap", "note_hygiene"}
	if goal == "submission" {
		notes = append(notes, "note_submission")
	}
	if belt <= 1 {
		notes = append(notes, "note_beginner")
	}
	return Report{
		Metrics: []KV{
			{"positions", fmt.Sprintf("%d", len(seq))},
			{"minutes_used", fmt.Sprintf("%d", usedMins)},
			{"escapes", fmt.Sprintf("%d", escapes)},
			{"chain_score", fmt.Sprintf("%d", chain)},
		},
		Rows: rows, HeroValues: hero, HeroLabels: labels, Notes: notes,
	}
}
