package main

import (
	"os"
	"strings"
	"testing"
)

func TestDemoReport(t *testing.T) {
	r, err := BuildReport(DemoDeliveries())
	if err != nil {
		t.Fatal(err)
	}
	if r.Total != 10 || r.Delivered != 7 || r.Pending != 2 || r.Failed != 1 {
		t.Fatalf("totals %+v", r)
	}
	if r.OnTime != 4 || r.Late != 3 || r.OnTimePct != 57.14 {
		t.Fatalf("on time %d %d %.2f", r.OnTime, r.Late, r.OnTimePct)
	}
	if r.AvgDelayHours != 0.32 || r.AvgAttempts != 1.6 {
		t.Fatalf("avg delay %.2f attempts %.2f", r.AvgDelayHours, r.AvgAttempts)
	}
	if len(r.Zones) != 5 || r.Zones[0].Zone != "Center" || r.Zones[4].Zone != "West" {
		t.Fatalf("zones %+v", r.Zones)
	}
	// South: 2 delivered, both on time.
	for _, z := range r.Zones {
		if z.Zone == "South" && (z.Delivered != 2 || z.OnTimePct != 100) {
			t.Fatalf("south %+v", z)
		}
		if z.Zone == "North" && (z.Failed != 1 || z.OnTimePct != 100 || z.AvgAttempts != 2) {
			t.Fatalf("north %+v", z)
		}
	}
}

func TestTimelineOrder(t *testing.T) {
	ds := DemoDeliveries()
	// Reverse input: timeline must still be ordered by promised hour.
	for i, j := 0, len(ds)-1; i < j; i, j = i+1, j-1 {
		ds[i], ds[j] = ds[j], ds[i]
	}
	r, err := BuildReport(ds)
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i < len(r.Timeline); i++ {
		if r.Timeline[i].PromisedHour < r.Timeline[i-1].PromisedHour {
			t.Fatalf("timeline not ordered at %d", i)
		}
	}
	if r.Timeline[0].ID != "D-101" || r.Timeline[9].ID != "D-110" {
		t.Fatalf("timeline ends %s %s", r.Timeline[0].ID, r.Timeline[9].ID)
	}
}

func TestReportErrors(t *testing.T) {
	bad := [][]Delivery{
		nil,
		{{ID: "", Zone: "North", Status: "pending", PromisedHour: 9}},
		{{ID: "A", Zone: "", Status: "pending", PromisedHour: 9}},
		{{ID: "A", Zone: "North", Status: "lost", PromisedHour: 9}},
		{{ID: "A", Zone: "North", Status: "delivered", PromisedHour: 9}}, // no deliveredHour
		{{ID: "A", Zone: "North", Status: "pending", PromisedHour: 25}},
		{{ID: "A", Zone: "North", Status: "pending", PromisedHour: 9, Attempts: -1}},
		{{ID: "A", Zone: "North", Status: "pending", PromisedHour: 9},
			{ID: "A", Zone: "South", Status: "pending", PromisedHour: 10}},
	}
	for i, ds := range bad {
		if _, err := BuildReport(ds); err == nil {
			t.Errorf("case %d should fail", i)
		}
	}
}

func TestEarlyCountsAsZeroDelay(t *testing.T) {
	r, err := BuildReport([]Delivery{
		{"A", "North", "delivered", 10, hour(8), 1},
		{"B", "North", "delivered", 10, hour(11), 1},
	})
	if err != nil || r.AvgDelayHours != 0.5 || r.OnTimePct != 50 {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoDeliveries()), ChartSVG(DemoDeliveries())
	if a != b || !strings.Contains(a, "North") || !strings.Contains(a, "57.14% on time") {
		t.Fatal("chart")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1220-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	// Same key set in the three dictionaries: each key appears 3 times as key:"
	keys := []string{"title", "subtitle", "timeline", "zones", "zonehint", "ontime", "total",
		"delivered", "pending", "failed", "avgdelay", "avgattempts", "zoneLabel", "promised",
		"deliveredat", "attempts", "stDelivered", "stPending", "stFailed", "onTimeBadge",
		"lateBadge", "try", "tryhint", "report", "limits", "ok", "err"}
	for _, key := range keys {
		if n := strings.Count(pageHTML, "{"+key+":\"") + strings.Count(pageHTML, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3", key, n)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
