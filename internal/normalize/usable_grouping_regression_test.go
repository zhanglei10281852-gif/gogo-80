package normalize

import (
	"testing"

	"FluWatershed/internal/qc"
)

func TestUsableBySiteExcludesQualityFailures(t *testing.T) {
	points := []Point{
		{ResultID: "RES-1", SiteID: "SITE-A", Day: "2026-03-01", Usable: true, Verdict: qc.Pass, SignalValue: 100},
		{ResultID: "RES-2", SiteID: "SITE-A", Day: "2026-03-02", Usable: false, Verdict: qc.Fail, SignalValue: 900000},
		{ResultID: "RES-3", SiteID: "SITE-B", Day: "2026-03-02", Usable: false, Verdict: qc.Fail, SignalValue: 700000},
	}

	usable := UsableBySite(points)
	if got := len(usable["SITE-A"]); got != 1 {
		t.Fatalf("SITE-A usable points = %d, want only the quality-passing one", got)
	}
	if usable["SITE-A"][0].ResultID != "RES-1" {
		t.Fatalf("SITE-A kept %s", usable["SITE-A"][0].ResultID)
	}
	if _, present := usable["SITE-B"]; present {
		t.Fatalf("SITE-B appears with only failing results: %+v", usable["SITE-B"])
	}
	if len(usable) != 1 {
		t.Fatalf("usable groups = %d, want one", len(usable))
	}

	all := BySite(points)
	if len(all["SITE-A"]) != 2 || len(all["SITE-B"]) != 1 {
		t.Fatalf("BySite must keep every point: %+v", all)
	}
}
