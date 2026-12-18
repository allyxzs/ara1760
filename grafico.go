package main

import (
	"fmt"
	"math"
	"strings"
)

// Deterministic chart of the demo plan (mat position map).
func GraficoSVG() string {
	r := Analyze(DemoInput())
	accent, bg, txt, muted := "#4ade80", "#07130c", "#ecfdf5", "#a7c9b2"
	vals := r.HeroValues
	mx := 1
	for _, v := range vals {
		if v > mx {
			mx = v
		}
	}
	parts := []string{}
	for _, m := range r.Metrics {
		parts = append(parts, m.K+" "+m.V)
	}
	s := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 760 420"><rect width="760" height="420" rx="24" fill="%s"/><text x="36" y="52" font-family="sans-serif" font-size="26" font-weight="700" fill="%s">ARA 1760 — Brazilian Jiu-Jitsu Planner</text>`, bg, txt)
	s += fmt.Sprintf(`<text x="36" y="90" font-family="sans-serif" font-size="16" fill="%s">%s</text>`, muted, strings.Join(parts, " · "))
	_ = math.Sin

	pts := ""
	for i, v := range vals {
		x := 80 + float64(i)*600/float64(max(1, len(vals)-1))
		y := 300 - 150*float64(v)/float64(mx)
		pts += fmt.Sprintf("%.0f,%.0f ", x, y)
	}
	s += fmt.Sprintf(`<polyline fill="none" stroke="%s" stroke-width="5" stroke-linejoin="round" opacity="0.75" points="%s"/>`, accent, pts)
	for i, v := range vals {
		x := 80 + float64(i)*600/float64(max(1, len(vals)-1))
		y := 300 - 150*float64(v)/float64(mx)
		s += fmt.Sprintf(`<circle cx="%.0f" cy="%.0f" r="%.0f" fill="%s" stroke="%s" stroke-width="3"/>`, x, y, 9+13*float64(v)/float64(mx), bg, accent)
		s += fmt.Sprintf(`<text x="%.0f" y="%.0f" font-family="sans-serif" font-size="15" font-weight="700" fill="%s" text-anchor="middle">%d</text>`, x, y+5, txt, i+1)
	}

	s += fmt.Sprintf(`<text x="36" y="392" font-family="sans-serif" font-size="15" fill="%s">node size = control score · escapes always in the chain</text></svg>`, muted) + "\n"
	return s
}
