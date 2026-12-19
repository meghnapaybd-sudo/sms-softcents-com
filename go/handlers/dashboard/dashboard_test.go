package dashboard

import (
	"testing"
	"time"
)

func TestParseFilterPHPParity(t *testing.T) {
	now := time.Date(2026, 12, 18, 15, 30, 0, 0, time.Local)
	cases := []struct {
		filter, start, end, label, mode string
	}{
		{"today", "", "", "Today (18 Dec 2026)", "hourly"},
		{"yesterday", "", "", "Yesterday (17 Dec 2026)", "hourly"},
		{"last_7_days", "", "", "Last 7 Days", "daily"},
		{"this_month", "", "", "This Month (December 2026)", "daily"},
		{"last_month", "", "", "Last Month (November 2026)", "daily"},
		{"this_year", "", "", "This Year (2026)", "monthly"},
		{"all_time", "", "", "All Time", "monthly"},
		{"custom", "2026-12-01", "2026-12-01", "01 Dec 2026", "hourly"},
		{"custom", "2026-12-01", "2026-12-10", "01 Dec 2026 - 10 Dec 2026", "daily"},
		{"custom", "2026-01-01", "2026-12-10", "01 Jan 2026 - 10 Dec 2026", "monthly"},
		{"bogus", "", "", "Today (18 Dec 2026)", "hourly"},
	}
	for _, c := range cases {
		w := parseFilter(c.filter, c.start, c.end, now)
		if w.Label != c.label || w.Mode != c.mode {
			t.Errorf("%s: got %q/%s want %q/%s", c.filter, w.Label, w.Mode, c.label, c.mode)
		}
	}
	// Today window is exactly the calendar day, half-open.
	w := parseFilter("today", "", "", now)
	if !w.From.Equal(time.Date(2026, 12, 18, 0, 0, 0, 0, time.Local)) ||
		!w.To.Equal(time.Date(2026, 12, 19, 0, 0, 0, 0, time.Local)) {
		t.Errorf("today window %v..%v", w.From, w.To)
	}
	// 7 days = today + previous 6.
	w = parseFilter("last_7_days", "", "", now)
	if got := len(chartBuckets(w, now)); got != 7 {
		t.Errorf("7-day buckets = %d", got)
	}
}

func TestChartBuckets(t *testing.T) {
	now := time.Date(2026, 12, 18, 15, 30, 0, 0, time.Local)
	hourly := chartBuckets(parseFilter("today", "", "", now), now)
	if len(hourly) != 24 || hourly[0].Label != "00:00" || hourly[23].Label != "23:00" {
		t.Fatalf("hourly buckets wrong: %d", len(hourly))
	}
	monthly := chartBuckets(parseFilter("this_year", "", "", now), now)
	if len(monthly) != 12 || monthly[0].Label != "Jan" || monthly[11].Label != "Dec" {
		t.Fatalf("monthly buckets wrong")
	}
	if len(monthly[0].Ranges) != 1 {
		t.Errorf("this_year Jan ranges = %d, want 1", len(monthly[0].Ranges))
	}
	// All time sums the same month across years (PHP GROUP BY month name).
	all := chartBuckets(parseFilter("all_time", "", "", now), now)
	if len(all[0].Ranges) != 5 { // 2022..2026
		t.Errorf("all_time Jan ranges = %d, want 5", len(all[0].Ranges))
	}
	// This month has one bucket per day of December.
	daily := chartBuckets(parseFilter("this_month", "", "", now), now)
	if len(daily) != 31 || daily[0].Label != "01 Dec" {
		t.Errorf("this_month buckets = %d first %q", len(daily), daily[0].Label)
	}
}

func TestStatusLabelAndTaka(t *testing.T) {
	for status, want := range map[string]string{
		"delivered": "Success", "sent": "Success", "success": "Success",
		"queued": "Pending", "pending": "Pending",
		"failed": "Failed", "undelivered": "Failed",
		"cancelled": "Failed", "canceled": "Failed",
	} {
		if got := statusLabel(status); got != want {
			t.Errorf("statusLabel(%q)=%q want %q", status, got, want)
		}
	}
	if got := formatTaka(640798); got != "৳6,407.98" {
		t.Errorf("formatTaka = %q", got)
	}
	if got := formatTaka(0); got != "৳0.00" {
		t.Errorf("formatTaka(0) = %q", got)
	}
	if got := tariffOr(0, 39); got != 39 {
		t.Errorf("tariffOr default = %d", got)
	}
}
