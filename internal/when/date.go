package when

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

func day(year int, month time.Month, d int, loc *time.Location) time.Time {
	return time.Date(year, month, d, 0, 0, 0, 0, loc)
}

func valid(year int, month time.Month, d int, loc *time.Location) (time.Time, bool) {
	made := day(year, month, d, loc)
	return made, made.Month() == month && made.Day() == d
}

func shift(from time.Time, by span, count int) time.Time {
	return from.AddDate(0, by.months*count, by.days*count)
}

func monthEnd(year int, month time.Month, loc *time.Location) time.Time {
	return day(year, month+1, 0, loc)
}

func weekStart(today time.Time) time.Time {
	return today.AddDate(0, 0, -((int(today.Weekday()) + 6) % 7))
}

func upcoming(today time.Time, weekday time.Weekday) time.Time {
	ahead := (int(weekday) - int(today.Weekday()) + 7) % 7
	if ahead == 0 {
		ahead = 7
	}
	return today.AddDate(0, 0, ahead)
}

func nextYearly(today time.Time, on func(year int) time.Time) time.Time {
	if this := on(today.Year()); !this.Before(today) {
		return this
	}
	return on(today.Year() + 1)
}

func Date(phrase string, today time.Time) (time.Time, bool) {
	today = day(today.Year(), today.Month(), today.Day(), today.Location())
	ws := lex(phrase)
	if len(ws) == 0 {
		return time.Time{}, false
	}
	if found, ok := shifted(ws, today); ok {
		return found, true
	}
	if found, ok := within(ws, today); ok {
		return found, true
	}
	return anchor(ws, today)
}

var backward = map[string]bool{"before": true, "ahead": true, "prior": true}
var forward = map[string]bool{"after": true, "following": true, "from": true, "since": true, "on": true}

func amount(ws []word, unitAt int) (int, bool) {
	at := unitAt - 1
	if at >= 0 && ws[at].text == "of" {
		at--
	}
	if at < 0 {
		return 1, false
	}
	if ws[at].counted && !ws[at].ordinal {
		return ws[at].number, true
	}
	return 1, ws[at].text == "the"
}

func shifted(ws []word, today time.Time) (time.Time, bool) {
	for i := 1; i < len(ws); i++ {
		unit, isUnit := units[ws[i-1].text]
		if !isUnit {
			continue
		}
		count, stated := amount(ws, i-1)
		direction := 0
		rest := ws[i:]
		switch {
		case backward[ws[i].text]:
			direction, rest = -1, ws[i+1:]
		case forward[ws[i].text] && (ws[i].text != "on" || stated):
			direction, rest = 1, ws[i+1:]
		case stated && ws[i-1].text != "morning" && ws[i-1].text != "evening" && ws[i-1].text != "afternoon" && ws[i-1].text != "night":
			if _, isDay := weekdays[ws[i].text]; isDay || ws[i].text == "today" || ws[i].text == "tomorrow" {
				direction = 1
			}
		}
		if direction == 0 || len(rest) == 0 {
			continue
		}
		if base, ok := anchor(rest, today); ok {
			return shift(base, unit, direction*count), true
		}
	}
	return time.Time{}, false
}

func within(ws []word, today time.Time) (time.Time, bool) {
	for i, w := range ws {
		if w.text != "in" && w.text != "within" {
			continue
		}
		at := i + 1
		for at < len(ws) && (ws[at].text == "about" || ws[at].text == "around" || ws[at].text == "under" || ws[at].text == "the" || ws[at].text == "next") {
			at++
		}
		count := 1
		if at < len(ws) && ws[at].text == "half" {
			at++
		}
		for at < len(ws) && ws[at].counted && !ws[at].ordinal {
			count = ws[at].number
			at++
		}
		if at < len(ws) && ws[at].text == "of" {
			at++
		}
		if at >= len(ws) {
			if w.text == "in" && at > i+1 && ws[at-1].counted {
				return today, true
			}
			continue
		}
		if ws[at].text == "working" && at+1 < len(ws) && units[ws[at+1].text].days == 1 {
			return working(today, count), true
		}
		if unit, ok := units[ws[at].text]; ok && ws[at].text != "morning" && ws[at].text != "evening" && ws[at].text != "afternoon" && ws[at].text != "night" {
			return shift(today, unit, count), true
		}
	}
	return time.Time{}, false
}

func working(from time.Time, count int) time.Time {
	for count > 0 {
		from = from.AddDate(0, 0, 1)
		if from.Weekday() != time.Saturday && from.Weekday() != time.Sunday {
			count--
		}
	}
	return from
}

var dotted = regexp.MustCompile(`^(\d{1,2})\.(\d)$`)
var early = regexp.MustCompile(`^[01]\d[0-5]\d$`)
var iso = regexp.MustCompile(`^(\d{4})-(\d{1,2})-(\d{1,2})$`)
var slashed = regexp.MustCompile(`^(\d{1,2})/(\d{1,2})(?:/(\d{2}|\d{4}))?$`)
var clock = regexp.MustCompile(`^(\d{1,2}([:.]\d{2})?(am|pm|ish)?|\d{4}hrs?|oclock|noon|midday|midnight|lunch|lunchtime|teatime|eod|cob|tonight|nightfall|bedtime|dinner|breakfast)$`)

func anchor(ws []word, today time.Time) (time.Time, bool) {
	steps := []func([]word, time.Time) (time.Time, bool){written, dayAndMonth, dayOfMonth, namedDay, weekday, relative, periods, occasion, monthAlone, moment}
	for _, step := range steps {
		if found, ok := step(ws, today); ok {
			return found, true
		}
	}
	return time.Time{}, false
}

func future(today time.Time, month time.Month, d int) (time.Time, bool) {
	this, ok := valid(today.Year(), month, d, today.Location())
	if !ok {
		return time.Time{}, false
	}
	if this.Before(today) {
		return valid(today.Year()+1, month, d, today.Location())
	}
	return this, true
}

func written(ws []word, today time.Time) (time.Time, bool) {
	for _, w := range ws {
		if parts := iso.FindStringSubmatch(w.text); parts != nil {
			y, _ := strconv.Atoi(parts[1])
			m, _ := strconv.Atoi(parts[2])
			d, _ := strconv.Atoi(parts[3])
			return valid(y, time.Month(m), d, today.Location())
		}
		if parts := dotted.FindStringSubmatch(w.text); parts != nil {
			d, _ := strconv.Atoi(parts[1])
			m, _ := strconv.Atoi(parts[2])
			return future(today, time.Month(m), d)
		}
		if parts := slashed.FindStringSubmatch(w.text); parts != nil {
			d, _ := strconv.Atoi(parts[1])
			m, _ := strconv.Atoi(parts[2])
			if parts[3] == "" {
				return future(today, time.Month(m), d)
			}
			y, _ := strconv.Atoi(parts[3])
			if y < 100 {
				y += 2000
			}
			return valid(y, time.Month(m), d, today.Location())
		}
	}
	return time.Time{}, false
}

func dayAndMonth(ws []word, today time.Time) (time.Time, bool) {
	for i, w := range ws {
		month, ok := months[w.text]
		if !ok {
			continue
		}
		d, after := 0, i+1
		switch {
		case i > 0 && ws[i-1].counted && ws[i-1].number <= 31 && ws[i-1].text != "a" && ws[i-1].text != "an":
			d = ws[i-1].number
		case i > 1 && ws[i-1].text == "of" && ws[i-2].counted && ws[i-2].number <= 31:
			d = ws[i-2].number
		case i+1 < len(ws) && numbered.MatchString(ws[i+1].text) && ws[i+1].number <= 31:
			d, after = ws[i+1].number, i+2
		case i+2 < len(ws) && ws[i+1].text == "the" && ws[i+2].ordinal && ws[i+2].number <= 31:
			d, after = ws[i+2].number, i+3
		}
		if d == 0 {
			continue
		}
		if after < len(ws) && ws[after].counted && ws[after].number >= 2000 && ws[after].number < 2200 {
			return valid(ws[after].number, month, d, today.Location())
		}
		return future(today, month, d)
	}
	return time.Time{}, false
}

func dayOfMonth(ws []word, today time.Time) (time.Time, bool) {
	for i, w := range ws {
		if !w.ordinal || w.number < 1 || w.number > 31 {
			continue
		}
		if i+1 < len(ws) {
			if _, isDay := weekdays[ws[i+1].text]; isDay || units[ws[i+1].text].known {
				continue
			}
		}
		for ahead := 0; ahead < 12; ahead++ {
			first := day(today.Year(), today.Month()+time.Month(ahead), 1, today.Location())
			if made, ok := valid(first.Year(), first.Month(), w.number, today.Location()); ok && !made.Before(today) {
				return made, true
			}
		}
	}
	return time.Time{}, false
}

func weekday(ws []word, today time.Time) (time.Time, bool) {
	for i, w := range ws {
		wanted, ok := weekdays[w.text]
		if !ok {
			continue
		}
		found := upcoming(today, wanted)
		if i > 0 && ws[i-1].text == "next" && found.Before(weekStart(today).AddDate(0, 0, 7)) {
			found = found.AddDate(0, 0, 7)
		}
		if i+1 < len(ws) && ws[i+1].text == "week" {
			found = found.AddDate(0, 0, 7)
		}
		return found, true
	}
	return time.Time{}, false
}

func relative(ws []word, today time.Time) (time.Time, bool) {
	s := joined(ws)
	switch {
	case has(s, "tomorrow", "in the morning", "first thing"):
		return today.AddDate(0, 0, 1), true
	case has(s, "today", "now", "this morning", "this afternoon", "this evening", "this eve", "this pm", "this am", "later today", "later on", "early evening"):
		return today, true
	}
	return time.Time{}, false
}

func part(s string, early, middle, late time.Time) time.Time {
	switch {
	case has(s, "end of", "late", "later", "back end of", "by the end of"):
		return late
	case has(s, "mid", "middle of", "midway through"):
		return middle
	}
	return early
}

func periods(ws []word, today time.Time) (time.Time, bool) {
	s := joined(ws)
	loc := today.Location()
	monday := weekStart(today)
	friday := monday.AddDate(0, 0, 4)
	if friday.Before(today) {
		friday = today
	}
	quarter := time.Month((int(today.Month())-1)/3*3 + 1)
	switch {
	case has(s, "mid week"):
		if wednesday := monday.AddDate(0, 0, 2); !wednesday.Before(today) {
			return wednesday, true
		}
		return monday.AddDate(0, 0, 9), true
	case has(s, "next weekend"):
		return monday.AddDate(0, 0, 12), true
	case has(s, "weekend"):
		if saturday := monday.AddDate(0, 0, 5); saturday.After(today) {
			return saturday, true
		}
		return today, true
	case has(s, "week after next"):
		return monday.AddDate(0, 0, 14), true
	case has(s, "next week"):
		return part(s, monday.AddDate(0, 0, 7), monday.AddDate(0, 0, 9), monday.AddDate(0, 0, 11)), true
	case has(s, "this week", "the week", "eow", "end of week", "week end"):
		return friday, true
	case has(s, "next month"):
		first := day(today.Year(), today.Month()+1, 1, loc)
		return part(s, first, first.AddDate(0, 0, 14), monthEnd(first.Year(), first.Month(), loc)), true
	case has(s, "this month", "the month", "eom", "end of month", "month end"):
		return monthEnd(today.Year(), today.Month(), loc), true
	case has(s, "next quarter"):
		return day(today.Year(), quarter+3, 1, loc), true
	case has(s, "this quarter", "the quarter", "eoq", "quarter end", "end of quarter"):
		return monthEnd(today.Year(), quarter+2, loc), true
	case has(s, "next year"):
		return part(s, day(today.Year()+1, 1, 1, loc), day(today.Year()+1, 7, 1, loc), day(today.Year()+1, 12, 31, loc)), true
	case has(s, "this year", "the year", "eoy", "year end", "end of year"):
		return day(today.Year(), 12, 31, loc), true
	}
	for q := 1; q <= 4; q++ {
		if has(s, "q"+strconv.Itoa(q)) {
			first := time.Month(q*3 - 2)
			start := nextYearly(today, func(year int) time.Time { return day(year, first, 1, loc) })
			if has(s, "end of") {
				return nextYearly(today, func(year int) time.Time { return monthEnd(year, first+2, loc) }), true
			}
			return start, true
		}
	}
	return time.Time{}, false
}

func easter(year int, loc *time.Location) time.Time {
	a, b, c := year%19, year/100, year%100
	d, e := b/4, b%4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i, k := c/4, c%4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	month := (h + l - 7*m + 114) / 31
	return day(year, time.Month(month), (h+l-7*m+114)%31+1, loc)
}

func nth(year int, month time.Month, weekday time.Weekday, n int, loc *time.Location) time.Time {
	first := day(year, month, 1, loc)
	return first.AddDate(0, 0, (int(weekday)-int(first.Weekday())+7)%7+7*(n-1))
}

type yearly struct {
	names []string
	on    func(year int, loc *time.Location) time.Time
}

func fixed(month time.Month, d int) func(int, *time.Location) time.Time {
	return func(year int, loc *time.Location) time.Time { return day(year, month, d, loc) }
}

func fromEaster(days int) func(int, *time.Location) time.Time {
	return func(year int, loc *time.Location) time.Time { return easter(year, loc).AddDate(0, 0, days) }
}

var occasions = []yearly{
	{[]string{"christmas eve"}, fixed(12, 24)},
	{[]string{"boxing day"}, fixed(12, 26)},
	{[]string{"new years eve", "nye", "hogmanay"}, fixed(12, 31)},
	{[]string{"new year", "new years", "new years day"}, fixed(1, 1)},
	{[]string{"christmas", "christmas day"}, fixed(12, 25)},
	{[]string{"halloween"}, fixed(10, 31)},
	{[]string{"bonfire night", "guy fawkes", "fireworks night"}, fixed(11, 5)},
	{[]string{"valentines", "valentines day"}, fixed(2, 14)},
	{[]string{"burns night"}, fixed(1, 25)},
	{[]string{"twelfth night"}, fixed(1, 5)},
	{[]string{"new tax year", "new financial year"}, fixed(4, 6)},
	{[]string{"tax year", "financial year"}, fixed(4, 5)},
	{[]string{"good friday"}, fromEaster(-2)},
	{[]string{"easter monday"}, fromEaster(1)},
	{[]string{"pancake day", "shrove tuesday"}, fromEaster(-47)},
	{[]string{"mothers day", "mothering sunday"}, fromEaster(-21)},
	{[]string{"easter", "easter sunday", "easter weekend"}, fromEaster(0)},
	{[]string{"fathers day"}, func(year int, loc *time.Location) time.Time { return nth(year, 6, time.Sunday, 3, loc) }},
	{[]string{"spring"}, fixed(3, 1)},
	{[]string{"summer"}, fixed(6, 1)},
	{[]string{"autumn"}, fixed(9, 1)},
	{[]string{"winter"}, fixed(12, 1)},
}

func occasion(ws []word, today time.Time) (time.Time, bool) {
	s := joined(ws)
	for _, o := range occasions {
		if has(s, o.names...) {
			return nextYearly(today, func(year int) time.Time { return o.on(year, today.Location()) }), true
		}
	}
	return time.Time{}, false
}

func namedDay(ws []word, today time.Time) (time.Time, bool) {
	s := joined(ws)
	for _, o := range occasions {
		for _, name := range o.names {
			last := name[strings.LastIndex(name, " ")+1:]
			if _, isDay := weekdays[last]; isDay && has(s, name) {
				return nextYearly(today, func(year int) time.Time { return o.on(year, today.Location()) }), true
			}
		}
	}
	return time.Time{}, false
}

func monthAlone(ws []word, today time.Time) (time.Time, bool) {
	s := joined(ws)
	for i, w := range ws {
		month, ok := months[w.text]
		if !ok || (w.text == "may" && i > 0 && !strings.Contains(" in by of before until from during mid end early late next this ", " "+ws[i-1].text+" ")) {
			continue
		}
		if (i > 0 && ws[i-1].counted && ws[i-1].text != "a" && ws[i-1].text != "an") || (i+1 < len(ws) && numbered.MatchString(ws[i+1].text)) {
			continue
		}
		loc := today.Location()
		return nextYearly(today, func(year int) time.Time {
			return part(s, day(year, month, 1, loc), day(year, month, 15, loc), monthEnd(year, month, loc))
		}), true
	}
	return time.Time{}, false
}

func moment(ws []word, today time.Time) (time.Time, bool) {
	s := joined(ws)
	if has(s, "close of play", "end of play", "end of the day", "end of day", "the hour", "half past", "quarter past", "quarter to", "after lunch", "after work", "before work", "before bed", "close of business", "after tea", "sunset", "sunrise") {
		return today, true
	}
	for i, w := range ws {
		if w.text == "half" && i+1 < len(ws) && ws[i+1].counted && ws[i+1].number <= 12 {
			return today, true
		}
		if early.MatchString(w.text) {
			return today, true
		}
		if !clock.MatchString(w.text) {
			continue
		}
		bare := w.counted && numbered.MatchString(w.text)
		if !bare || (w.number <= 24 && !w.ordinal && i > 0 && strings.Contains(" at by before around until til till after for ", " "+ws[i-1].text+" ")) {
			return today, true
		}
	}
	return time.Time{}, false
}
