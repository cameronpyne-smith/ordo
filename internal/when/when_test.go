package when

import (
	"testing"
	"time"
)

var tuesday = time.Date(2026, 12, 8, 15, 30, 0, 0, time.UTC)

func TestDate(t *testing.T) {
	cases := map[string]string{
		"today":                                  "2026-12-08",
		"by eod":                                 "2026-12-08",
		"tonight at 8":                           "2026-12-08",
		"at quarter past three":                  "2026-12-08",
		"by 17:45":                               "2026-12-08",
		"before 5":                               "2026-12-08",
		"in half an hour":                        "2026-12-08",
		"in 20 mins":                             "2026-12-08",
		"within the hour":                        "2026-12-08",
		"by close of play":                       "2026-12-08",
		"this afternoon":                         "2026-12-08",
		"tmrw":                                   "2026-12-09",
		"by tomorrow":                            "2026-12-09",
		"at 9am tomorrow":                        "2026-12-09",
		"tmrw lunchtime":                         "2026-12-09",
		"first thing":                            "2026-12-09",
		"in the morning":                         "2026-12-09",
		"the day after tomorrow":                 "2026-12-10",
		"on Thursday":                            "2026-12-10",
		"thurs 2:30":                             "2026-12-10",
		"b4 fri":                                 "2026-12-11",
		"by Friday":                              "2026-12-11",
		"Friday evening":                         "2026-12-11",
		"on tuesday":                             "2026-12-15",
		"next Friday":                            "2026-12-18",
		"next monday":                            "2026-12-14",
		"Friday week":                            "2026-12-18",
		"a week on Thursday":                     "2026-12-17",
		"a week tomorrow":                        "2026-12-16",
		"first thing Monday":                     "2026-12-14",
		"before the open mic on fri":             "2026-12-11",
		"in 3 days":                              "2026-12-11",
		"in a couple of days":                    "2026-12-10",
		"in a fortnight":                         "2026-12-22",
		"within 7 days":                          "2026-12-15",
		"in 2 weeks at the earliest":             "2026-12-22",
		"in a month":                             "2027-01-08",
		"3 days from now":                        "2026-12-11",
		"by the end of the week":                 "2026-12-11",
		"eow":                                    "2026-12-11",
		"next week":                              "2026-12-14",
		"early next week":                        "2026-12-14",
		"by the end of next week":                "2026-12-18",
		"this weekend":                           "2026-12-12",
		"next weekend":                           "2026-12-19",
		"by eom":                                 "2026-12-31",
		"by the end of the month":                "2026-12-31",
		"sometime next month":                    "2027-01-01",
		"end of next month":                      "2027-01-31",
		"by the end of the year":                 "2026-12-31",
		"the 14th":                               "2026-12-14",
		"w/c 14th":                               "2026-12-14",
		"by the 5th":                             "2027-01-05",
		"on the 8th":                             "2026-12-08",
		"by 5th dec":                             "2027-12-05",
		"3rd Feb":                                "2027-02-03",
		"on 14 June":                             "2027-06-14",
		"the 20th of March":                      "2027-03-20",
		"March 3":                                "2027-03-03",
		"3 February 2028":                        "2028-02-03",
		"14/6":                                   "2027-06-14",
		"by 24/12":                               "2026-12-24",
		"1/3/27":                                 "2027-03-01",
		"2026-12-25":                             "2026-12-25",
		"in March":                               "2027-03-01",
		"by the end of January":                  "2027-01-31",
		"mid February":                           "2027-02-15",
		"not before September":                   "2027-09-01",
		"before Christmas":                       "2026-12-25",
		"by xmas eve":                            "2026-12-24",
		"before Easter":                          "2027-03-28",
		"in the new year":                        "2027-01-01",
		"this spring":                            "2027-03-01",
		"2 weeks before xmas":                    "2026-12-11",
		"the day before mothers day":             "2027-03-06",
		"2 days before the 20th":                 "2026-12-18",
		"a few days before the 14th":             "2026-12-11",
		"the day before we fly on the 12th":      "2026-12-11",
		"a week before her birthday on the 19th": "2026-12-12",
		"2 weeks ahead of the Elbow gig on 13 March":      "2027-02-27",
		"before Kate's parents come for lunch on Sunday":  "2026-12-13",
		"an hour before parents evening at 6":             "2026-12-08",
		"any day after Tuesday":                           "2026-12-16",
		"from the 2nd":                                    "2027-01-02",
		"starting ten days before planting out on 24 May": "2027-05-14",
		"Not before Easter Monday":                        "2027-03-29",
		"by half 12":                                      "2026-12-08",
		"at half eight":                                   "2026-12-08",
		"0900":                                            "2026-12-08",
		"this eve":                                        "2026-12-08",
		"by close of business":                            "2026-12-08",
		"in 15":                                           "2026-12-08",
		"by mid-March":                                    "2027-03-15",
		"mid-week":                                        "2026-12-09",
		"nxt wknd":                                        "2026-12-19",
		"at 0800 on 14.1":                                 "2027-01-14",
		"Mon-Wed":                                         "2026-12-14",
		"in 2 working days":                               "2026-12-10",
		"within 5 working days":                           "2026-12-15",
		"After the end of the tax year":                   "2027-04-05",
		"end of q1":                                       "2027-03-31",
	}
	for phrase, want := range cases {
		got, ok := Date(phrase, tuesday)
		if !ok {
			t.Errorf("%q: no date, want %s", phrase, want)
		} else if got.Format("2006-01-02") != want {
			t.Errorf("%q: %s, want %s", phrase, got.Format("2006-01-02"), want)
		}
	}
}

func TestAPhraseWithNoDateResolvesToNothing(t *testing.T) {
	for _, phrase := range []string{"", "before the audit", "by the next release", "when it stops raining", "the plumber", "at Deliveroo", "before 50 people arrive"} {
		if got, ok := Date(phrase, tuesday); ok {
			t.Errorf("%q: %s, want nothing", phrase, got.Format("2006-01-02"))
		}
	}
}

func TestADayThatDoesNotExistResolvesToNothing(t *testing.T) {
	for _, phrase := range []string{"31/2", "30 February", "2027-13-01"} {
		if got, ok := Date(phrase, tuesday); ok {
			t.Errorf("%q: %s, want nothing", phrase, got.Format("2006-01-02"))
		}
	}
}

func TestAWeekdayNamedOnThatDayMeansNextWeek(t *testing.T) {
	got, _ := Date("on Tuesday", tuesday)
	if got.Format("2006-01-02") != "2026-12-15" {
		t.Errorf("got %s", got.Format("2006-01-02"))
	}
}

func TestEaster(t *testing.T) {
	for year, want := range map[int]string{2024: "03-31", 2025: "04-20", 2026: "04-05", 2027: "03-28", 2038: "04-25"} {
		if got := easter(year, time.UTC).Format("01-02"); got != want {
			t.Errorf("easter %d: %s, want %s", year, got, want)
		}
	}
}

func TestRule(t *testing.T) {
	cases := map[[2]string]string{
		{"every", "daily"}:                                 "daily",
		{"every", "Daily:"}:                                "daily",
		{"every", "every day"}:                             "daily",
		{"every", "each morning"}:                          "daily",
		{"every", "every night before bed"}:                "daily",
		{"every", "nightly"}:                               "daily",
		{"every", "every evening at 6"}:                    "daily",
		{"every", "every tuesday"}:                         "weekly on tue",
		{"every", "Wednesdays:"}:                           "weekly on wed",
		{"every", "on mondays and fridays at 8.20"}:        "weekly on mon,fri",
		{"every", "mon wed fri at 6.30"}:                   "weekly on mon,wed,fri",
		{"every", "every saturday at 11pm"}:                "weekly on sat",
		{"every", "every weekday at 8:15"}:                 "weekly on mon,tue,wed,thu,fri",
		{"every", "weekends"}:                              "weekly on sat,sun",
		{"every", "weekly"}:                                "1w",
		{"every", "wkly"}:                                  "1w",
		{"every", "every week"}:                            "1w",
		{"every", "fortnightly"}:                           "2w",
		{"every", "every other week"}:                      "2w",
		{"every", "alternate saturdays"}:                   "2w",
		{"every", "every 2 weeks"}:                         "2w",
		{"every", "every 3 days"}:                          "3d",
		{"every", "monthly"}:                               "1m",
		{"every", "every month"}:                           "1m",
		{"every", "on the 1st of every month"}:             "monthly on 1",
		{"every", "monthly on the 5th"}:                    "monthly on 5",
		{"every", "the first of each month"}:               "monthly on 1",
		{"every", "on the last day of each month"}:         "monthly on last",
		{"every", "quarterly"}:                             "3m",
		{"every", "every 6 months"}:                        "6m",
		{"every", "yearly"}:                                "12m",
		{"every", "annually"}:                              "12m",
		{"every", "every year"}:                            "12m",
		{"every", "every 15 March"}:                        "yearly on 03-15",
		{"every", "each January"}:                          "yearly on 01-01",
		{"every", "every Christmas"}:                       "yearly on 12-25",
		{"every", "every spring"}:                          "yearly on 03-01",
		{"every", "Mon-Fri at 5pm"}:                        "weekly on mon,tue,wed,thu,fri",
		{"every", "monday to thursday"}:                    "weekly on mon,tue,wed,thu",
		{"every", "Tue/Thu/Sat"}:                           "weekly on tue,thu,sat",
		{"every", "alt sats"}:                              "2w",
		{"every", "6-monthly"}:                             "6m",
		{"every", "two-weekly"}:                            "2w",
		{"every", "first thing every Monday"}:              "weekly on mon",
		{"every", "Lunchtimes"}:                            "daily",
		{"after", "3 weeks after the last one"}:            "3w",
		{"after", "every 6 months since the last service"}: "6m",
		{"after", "a fortnight after each cut"}:            "2w",
		{"after", "10 days after the last"}:                "10d",
		{"after", "a year after the last one"}:             "12m",
	}
	for input, want := range cases {
		got, ok := Rule(input[0], input[1])
		if !ok {
			t.Errorf("%s %q: no rule, want %s", input[0], input[1], want)
		} else if got != want {
			t.Errorf("%s %q: %s, want %s", input[0], input[1], got, want)
		}
	}
}

func TestAScheduleTheRulesCannotSayResolvesToNothing(t *testing.T) {
	for _, phrase := range []string{"", "twice a week", "3x weekly", "2x daily", "three times a year", "the last Friday of each month", "the first Monday of the month", "hourly", "termly", "whenever"} {
		if got, ok := Rule("every", phrase); ok {
			t.Errorf("%q: %s, want nothing", phrase, got)
		}
	}
	if got, ok := Rule("", "every tuesday"); ok {
		t.Errorf("no kind: %s, want nothing", got)
	}
}
