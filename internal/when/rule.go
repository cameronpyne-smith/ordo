package when

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

var dayNames = map[time.Weekday]string{
	time.Monday: "mon", time.Tuesday: "tue", time.Wednesday: "wed", time.Thursday: "thu",
	time.Friday: "fri", time.Saturday: "sat", time.Sunday: "sun",
}

var multiple = regexp.MustCompile(` (\d+x|x\d+) `)

func interval(by span, count int) string {
	switch {
	case by.months > 0:
		return fmt.Sprintf("%dm", by.months*count)
	case by.days%7 == 0 && by.days > 0:
		return fmt.Sprintf("%dw", by.days/7*count)
	case by.days > 0:
		return fmt.Sprintf("%dd", by.days*count)
	}
	return ""
}

func counted(ws []word) (string, bool) {
	for i, w := range ws {
		unit, ok := units[w.text]
		if !ok || (unit.days == 0 && unit.months == 0) || w.text == "morning" || w.text == "evening" || w.text == "afternoon" || w.text == "night" || w.text == "nights" {
			continue
		}
		count, _ := amount(ws, i)
		if i > 0 && ws[i-1].ordinal {
			count = ws[i-1].number
		}
		return interval(unit, count), true
	}
	return "", false
}

func Rule(kind, phrase string) (string, bool) {
	ws := lex(phrase)
	if len(ws) == 0 {
		return "", false
	}
	if kind == "after" {
		return counted(ws)
	}
	if kind != "every" {
		return "", false
	}
	s := strings.ReplaceAll(joined(ws), " first thing ", " ")
	if has(s, "times", "twice", "thrice", "hourly", "termly") || multiple.MatchString(s) {
		return "", false
	}
	every := has(s, "other", "alternate", "second", "2nd", "fortnightly", "fortnight")
	placed := has(s, "first", "last", "third", "3rd", "fourth", "4th", "1st")
	var days []time.Weekday
	seen := map[time.Weekday]bool{}
	for i, w := range ws {
		d, ok := weekdays[w.text]
		if !ok {
			continue
		}
		if i > 1 && (ws[i-1].text == "to" || ws[i-1].text == "through" || ws[i-1].text == "thru") && len(days) > 0 {
			for between := days[len(days)-1]; between != d; {
				between = (between + 1) % 7
				if !seen[between] {
					seen[between] = true
					days = append(days, between)
				}
			}
			continue
		}
		if !seen[d] {
			seen[d] = true
			days = append(days, d)
		}
	}
	switch {
	case has(s, "weekday", "weekdays", "weeknight", "weeknights", "working day", "school day", "school night") && len(days) == 0:
		return "weekly on mon,tue,wed,thu,fri", true
	case has(s, "weekend", "weekends") && len(days) == 0:
		if every {
			return "2w", true
		}
		return "weekly on sat,sun", true
	case len(days) > 0 && (placed || has(s, "month", "monthly", "year", "yearly")):
		return "", false
	case len(days) > 0 && every:
		return "2w", true
	case len(days) > 0:
		sort.Slice(days, func(a, b int) bool { return (int(days[a])+6)%7 < (int(days[b])+6)%7 })
		names := make([]string, len(days))
		for i, d := range days {
			names[i] = dayNames[d]
		}
		return "weekly on " + strings.Join(names, ","), true
	}
	if has(s, "first of", "first day") {
		return "monthly on 1", true
	}
	if has(s, "last day", "month end", "end of the month", "end of every month", "end of each month", "end of month", "eom") {
		return "monthly on last", true
	}
	for i, w := range ws {
		if month, ok := months[w.text]; ok {
			d := 1
			switch {
			case i > 0 && ws[i-1].counted && ws[i-1].number <= 31 && ws[i-1].text != "a":
				d = ws[i-1].number
			case i > 1 && ws[i-1].text == "of" && ws[i-2].counted && ws[i-2].number <= 31:
				d = ws[i-2].number
			case i+1 < len(ws) && numbered.MatchString(ws[i+1].text) && ws[i+1].number <= 31:
				d = ws[i+1].number
			case w.text == "may":
				continue
			}
			return fmt.Sprintf("yearly on %02d-%02d", int(month), d), true
		}
	}
	for _, o := range occasions {
		if has(s, o.names...) {
			on := o.on(2001, time.UTC)
			if on2 := o.on(2002, time.UTC); on2.Month() != on.Month() || on2.Day() != on.Day() {
				return "12m", true
			}
			return fmt.Sprintf("yearly on %02d-%02d", int(on.Month()), on.Day()), true
		}
	}
	for i, w := range ws {
		if w.ordinal && w.number >= 1 && w.number <= 31 && (i+1 == len(ws) || !units[ws[i+1].text].known) {
			return fmt.Sprintf("monthly on %d", w.number), true
		}
	}
	if rule, ok := counted(ws); ok {
		if rule == "1d" {
			return "daily", true
		}
		return rule, true
	}
	switch {
	case has(s, "fortnightly"):
		return "2w", true
	case has(s, "daily", "morning", "mornings", "evening", "evenings", "night", "nights", "afternoon", "afternoons", "lunchtime", "bedtime"):
		return "daily", true
	case has(s, "weekly"):
		return "1w", true
	case has(s, "bimonthly", "bi-monthly"):
		return "2m", true
	case has(s, "monthly"):
		return "1m", true
	case has(s, "quarterly", "quarter"):
		return "3m", true
	case has(s, "biannually", "biannual", "half-yearly", "half yearly"):
		return "6m", true
	case has(s, "yearly"):
		return "12m", true
	}
	return "", false
}
