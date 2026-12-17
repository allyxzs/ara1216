package main

import (
	"fmt"
	"html"
	"strings"
)

// ChartSVG renders bottleneck-score bars per stage (ranked), with the
// severity thresholds, deterministic byte-for-byte.
func ChartSVG(stages []Stage) string {
	sum, err := Diagnose(stages)
	if err != nil {
		return ""
	}
	colors := map[string]string{"critical": "#fb7185", "high": "#f97316", "medium": "#facc15", "low": "#34d399"}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 460" role="img" aria-label="Bottleneck score by logistics stage">` + "\n")
	b.WriteString(`<rect width="880" height="460" fill="#160a10"/><text x="40" y="46" font-family="monospace" font-size="24" font-weight="700" fill="#fff1f2">ARA 1216 — Bottleneck score by stage (0-100)</text>` + "\n")
	// threshold lines: scale 0..100 -> x 240..800
	for _, th := range []struct {
		v float64
		l string
	}{{35, "medium 35"}, {55, "high 55"}, {75, "critical 75"}} {
		x := 240 + th.v/100*560
		b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="70" x2="%.1f" y2="410" stroke="#fb7185" stroke-dasharray="5 5" opacity="0.55"/><text x="%.1f" y="432" font-family="monospace" font-size="13" fill="#fda4af">%s</text>`+"\n", x, x, x-34, th.l))
	}
	for i, r := range sum.Stages {
		y := 86 + i*64
		w := r.Score / 100 * 560
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="16" fill="#ffe4e6">%s</text>`, y+22, html.EscapeString(r.Stage)))
		b.WriteString(fmt.Sprintf(`<rect x="240" y="%d" width="%.1f" height="34" rx="9" fill="%s"/>`, y, w, colors[r.Severity]))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="16" font-weight="700" fill="#ffffff">%.1f %s</text>`+"\n", 252+w, y+22, r.Score, r.Severity))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
