//go:build github_live

package main

import (
	"os"
	"testing"
	"time"
)

// Exercise the real endpoint over the same Sunday-to-Saturday interval checked with curl.
func TestLiveGitHubContributionCalendar(t *testing.T) {
	from := time.Date(2026, 11, 8, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 0, 7).Add(-time.Second)
	calendar, err := fetchContributionCalendar(os.Getenv("BLOG_GITHUB_TOKEN"), "gulfcode-cn", from, to)
	if err != nil {
		t.Fatal(err)
	}
	if len(calendar.ContributionWeeks) != 1 || len(calendar.ContributionWeeks[0].ContributionDays) != 7 {
		t.Fatal("expected one calendar week with seven days")
	}
	total := 0
	for i, day := range calendar.ContributionWeeks[0].ContributionDays {
		wantDate := from.AddDate(0, 0, i).Format(time.DateOnly)
		if day.Date != wantDate || day.ContributionCount < 0 || day.ContributionLevel == "" {
			t.Fatalf("invalid contribution day for %s: %+v", wantDate, day)
		}
		total += day.ContributionCount
		t.Logf("%s: %d (%s)", day.Date, day.ContributionCount, day.ContributionLevel)
	}
	if total != calendar.TotalContributions {
		t.Fatalf("daily counts add up to %d, calendar total is %d", total, calendar.TotalContributions)
	}
}
