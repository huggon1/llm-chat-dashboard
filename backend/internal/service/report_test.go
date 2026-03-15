package service

import (
	"testing"
	"time"

	"llm-dashboard/internal/model"
)

func TestParseDateRangeUsesExclusiveEnd(t *testing.T) {
	from, to, err := ParseDateRange("2026-03-01", "2026-03-15")
	if err != nil {
		t.Fatalf("ParseDateRange returned error: %v", err)
	}

	expectedFrom := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	expectedTo := time.Date(2026, 3, 16, 0, 0, 0, 0, time.UTC)

	if !from.Equal(expectedFrom) {
		t.Fatalf("expected from %s, got %s", expectedFrom, from)
	}
	if !to.Equal(expectedTo) {
		t.Fatalf("expected to %s, got %s", expectedTo, to)
	}
}

func TestResolveReportWindowWeeklyDefaults(t *testing.T) {
	now := time.Date(2026, 3, 15, 13, 30, 0, 0, time.UTC)

	periodType, fromDate, toDate, _, filterEnd, prevFromDate, prevToDate, _, prevEnd, err := resolveReportWindow(
		model.GenerateReportRequest{PeriodType: "weekly"},
		now,
	)
	if err != nil {
		t.Fatalf("resolveReportWindow returned error: %v", err)
	}

	if periodType != "weekly" {
		t.Fatalf("expected weekly period, got %q", periodType)
	}
	if !fromDate.Equal(time.Date(2026, 3, 9, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected from date %s", fromDate)
	}
	if !toDate.Equal(time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected to date %s", toDate)
	}
	if !filterEnd.Equal(time.Date(2026, 3, 16, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected filter end %s", filterEnd)
	}
	if !prevFromDate.Equal(time.Date(2026, 3, 2, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected previous from date %s", prevFromDate)
	}
	if !prevToDate.Equal(time.Date(2026, 3, 8, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected previous to date %s", prevToDate)
	}
	if !prevEnd.Equal(time.Date(2026, 3, 9, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected previous filter end %s", prevEnd)
	}
}

func TestResolveReportWindowRejectsInvalidRange(t *testing.T) {
	_, _, _, _, _, _, _, _, _, err := resolveReportWindow(
		model.GenerateReportRequest{From: "2026-03-15", To: "2026-03-01"},
		time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC),
	)
	if err == nil {
		t.Fatal("expected validation error")
	}
}
