package main

import (
	"fmt"
	"strings"
)

// ChartSVG renders deliveries by zone (delivered mint, pending amber,
// failed red), deterministic byte-for-byte.
func ChartSVG(deliveries []Delivery) string {
	rep, err := BuildReport(deliveries)
	if err != nil {
		rep = Report{}
	}
	maxTotal := 1
	for _, z := range rep.Zones {
		if z.Total > maxTotal {
			maxTotal = z.Total
		}
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 460" role="img" aria-label="Deliveries by zone">` + "\n")
	b.WriteString(`<rect width="880" height="460" fill="#06110d"/><text x="40" y="46" font-family="monospace" font-size="24" font-weight="700" fill="#e6fff4">ARA 1220 — Deliveries by zone</text>` + "\n")
	b.WriteString(`<rect x="40" y="62" width="18" height="14" rx="4" fill="#2ee6a8"/><text x="66" y="74" font-family="monospace" font-size="14" fill="#b9f4dc">delivered</text><rect x="180" y="62" width="18" height="14" rx="4" fill="#fbbf24"/><text x="206" y="74" font-family="monospace" font-size="14" fill="#fde68a">pending</text><rect x="300" y="62" width="18" height="14" rx="4" fill="#fb7185"/><text x="326" y="74" font-family="monospace" font-size="14" fill="#fecdd3">failed</text>` + "\n")
	scale := 520.0 / float64(maxTotal)
	for i, z := range rep.Zones {
		y := 104 + i*64
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="16" fill="#c9f7e3">%s</text>`, y+23, z.Zone))
		x := 200.0
		for _, seg := range []struct {
			n     int
			color string
		}{{z.Delivered, "#2ee6a8"}, {z.Pending, "#fbbf24"}, {z.Failed, "#fb7185"}} {
			if seg.n == 0 {
				continue
			}
			w := float64(seg.n) * scale
			b.WriteString(fmt.Sprintf(`<rect x="%.1f" y="%d" width="%.1f" height="34" rx="9" fill="%s"/>`, x, y, w, seg.color))
			x += w + 4
		}
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="16" font-weight="700" fill="#ffffff">%d/%d · %.0f%% on time</text>`+"\n", x+8, y+23, z.Delivered, z.Total, z.OnTimePct))
	}
	b.WriteString(fmt.Sprintf(`<text x="40" y="436" font-family="monospace" font-size="15" fill="#7fd8b4">total %d · delivered %d · pending %d · failed %d · %.2f%% on time · avg delay %.2f h</text>`+"\n",
		rep.Total, rep.Delivered, rep.Pending, rep.Failed, rep.OnTimePct, rep.AvgDelayHours))
	b.WriteString("</svg>\n")
	return b.String()
}
