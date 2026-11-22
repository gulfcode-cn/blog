package main

import (
	"strings"
	"testing"
	"time"
)

func TestSaveContributionCalendarDaySequence(t *testing.T) {
	const login = "gulfcode-cn"
	zone := time.FixedZone("UTC+8", 8*60*60)
	// UTC 从周六 2 月 28 日到周一 3 月 1 日，跨周并包含闰日。
	from := time.Date(2004, 2, 29, 1, 0, 0, 0, zone)
	to := time.Date(2004, 3, 1, 19, 0, 0, 0, zone)
	first := ContributionDay{"2004-02-28", 0, "NONE"}
	second := ContributionDay{"2004-02-29", 2, "FIRST_QUARTILE"}
	last := ContributionDay{"2004-03-01", 0, "NONE"}
	extra := ContributionDay{"2004-03-02", 0, "NONE"}
	for _, tc := range []struct {
		name      string
		days      []ContributionDay
		wantError string
	}{
		{"complete", []ContributionDay{first, second, last}, ""},
		{"empty", nil, "missing contribution day 2004-02-28"},
		{"missing start", []ContributionDay{second, last}, "expected contribution day 2004-02-28"},
		{"missing middle", []ContributionDay{first, last}, "expected contribution day 2004-02-29"},
		{"missing end", []ContributionDay{first, second}, "missing contribution day 2004-03-01"},
		{"duplicate", []ContributionDay{first, second, second}, "expected contribution day 2004-03-01"},
		{"out of order", []ContributionDay{first, last, second}, "expected contribution day 2004-02-29"},
		{"too many", []ContributionDay{first, second, last, extra}, "unexpected contribution day"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := testApplication(t)
			_, err := app.db.Exec(`
				INSERT INTO contribution_calendar VALUES (?, '2004-02-28', '2004-02-28', 1);
				INSERT INTO day VALUES (?, '2004-02-28', 9, 'FOURTH_QUARTILE');
			`, login, login)
			if err != nil {
				t.Fatal(err)
			}
			calendar := ContributionCalendar{}
			if len(tc.days) > 0 {
				calendar.ContributionWeeks = []ContributionWeek{{ContributionDays: tc.days[:1]}, {ContributionDays: tc.days[1:]}}
			}
			err = app.saveContributionCalendar(login, calendar, from, to)
			if tc.wantError == "" && err != nil {
				t.Fatal(err)
			}
			if tc.wantError != "" && (err == nil || !strings.Contains(err.Error(), tc.wantError)) {
				t.Fatalf("got %v, want error containing %q", err, tc.wantError)
			}
			var through, date string
			var synced, count, rows int64
			err = app.db.QueryRow(`
				SELECT covered_through, synced_at, date, contribution_count, (SELECT count(*) FROM day)
				FROM contribution_calendar JOIN day ON contributor_login = login
			`).Scan(&through, &synced, &date, &count, &rows)
			if err != nil {
				t.Fatal(err)
			}
			if tc.wantError != "" {
				if through != first.Date || synced != 1 || rows != 1 || date != first.Date || count != 9 {
					t.Fatal("invalid calendar changed the stored snapshot")
				}
			} else if through != last.Date || synced == 1 || rows != 1 || date != second.Date || count != 2 {
				t.Fatal("complete calendar did not update the snapshot")
			}
		})
	}
}

func TestSaveContributionCalendarRefreshesLastCoveredDay(t *testing.T) {
	app := testApplication(t)
	const login = "gulfcode-cn"
	start := time.Date(2026, 11, 14, 0, 0, 0, 0, time.UTC)
	firstDay := ContributionDay{start.Format(time.DateOnly), 2, "FIRST_QUARTILE"}
	initial := ContributionCalendar{ContributionWeeks: []ContributionWeek{{ContributionDays: []ContributionDay{firstDay}}}}
	if err := app.saveContributionCalendar(login, initial, start, start.Add(10*time.Hour)); err != nil {
		t.Fatal(err)
	}
	var following []ContributionDay
	for i := 1; i <= 7; i++ {
		following = append(following, ContributionDay{start.AddDate(0, 0, i).Format(time.DateOnly), 0, "NONE"})
	}
	nextWeek := ContributionWeek{ContributionDays: following}
	end := start.AddDate(0, 0, 7)
	adjacent := ContributionCalendar{ContributionWeeks: []ContributionWeek{nextWeek}}
	if err := app.saveContributionCalendar(login, adjacent, start.AddDate(0, 0, 1), end); err == nil {
		t.Fatal("accepted a forward sync that skipped the last covered day")
	}
	firstDay.ContributionCount = 5
	firstDay.ContributionLevel = "SECOND_QUARTILE"
	rechecked := ContributionCalendar{ContributionWeeks: []ContributionWeek{{ContributionDays: []ContributionDay{firstDay}}, nextWeek}}
	if err := app.saveContributionCalendar(login, rechecked, start, end); err != nil {
		t.Fatal(err)
	}
	var count int
	var through string
	if err := app.db.QueryRow(`
		SELECT contribution_count, covered_through FROM day
		JOIN contribution_calendar ON contributor_login = login
		WHERE login = ? AND date = ?
	`, login, firstDay.Date).Scan(&count, &through); err != nil {
		t.Fatal(err)
	}
	if count != 5 || through != end.Format(time.DateOnly) {
		t.Fatalf("got last-day count %d and coverage through %s", count, through)
	}
}
