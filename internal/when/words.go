package when

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

type word struct {
	text    string
	number  int
	counted bool
	ordinal bool
}

type span struct {
	days, months int
	known        bool
}

var spellings = map[string]string{
	"tmrw": "tomorrow", "tmw": "tomorrow", "tmr": "tomorrow", "tomoz": "tomorrow", "2moro": "tomorrow", "2morrow": "tomorrow",
	"tomorow": "tomorrow", "tommorow": "tomorrow", "tommorrow": "tomorrow", "tomorro": "tomorrow",
	"tonite": "tonight", "2nite": "tonight", "tdy": "today", "2day": "today",
	"nxt": "next", "b4": "before", "wk": "week", "wks": "weeks", "mth": "month", "mths": "months", "yr": "year", "yrs": "years",
	"hr": "hour", "hrs": "hours", "min": "minute", "mins": "minutes", "xmas": "christmas", "wkly": "weekly", "mthly": "monthly",
	"biweekly": "fortnightly", "bi-weekly": "fortnightly", "annually": "yearly", "annual": "yearly", "nightly": "daily",
	"wkend": "weekend", "wkends": "weekends", "w/e": "weekend", "thrusday": "thursday", "wendesday": "wednesday", "wensday": "wednesday",
	"teusday": "tuesday", "firday": "friday", "satruday": "saturday", "febuary": "february", "tuseday": "tuesday", "saterday": "saturday",
	"wknd": "weekend", "wknds": "weekends", "wkday": "weekday", "wkdays": "weekdays", "tday": "today", "alt": "alternate", "oth": "other",
	"mons": "mondays", "weds": "wednesdays", "fris": "fridays", "sats": "saturdays", "suns": "sundays", "midweek": "mid-week",
	"bi-annually": "biannually", "semi-annually": "biannually", "lunchtimes": "lunchtime", "m-f": "mon-fri",
}

var weekdays = map[string]time.Weekday{
	"monday": time.Monday, "mon": time.Monday, "mondays": time.Monday,
	"tuesday": time.Tuesday, "tue": time.Tuesday, "tues": time.Tuesday, "tuesdays": time.Tuesday,
	"wednesday": time.Wednesday, "wed": time.Wednesday, "weds": time.Wednesday, "wednesdays": time.Wednesday,
	"thursday": time.Thursday, "thu": time.Thursday, "thur": time.Thursday, "thurs": time.Thursday, "thursdays": time.Thursday,
	"friday": time.Friday, "fri": time.Friday, "fridays": time.Friday,
	"saturday": time.Saturday, "sat": time.Saturday, "saturdays": time.Saturday,
	"sunday": time.Sunday, "sun": time.Sunday, "sundays": time.Sunday,
}

var months = map[string]time.Month{
	"january": 1, "jan": 1, "february": 2, "feb": 2, "march": 3, "mar": 3, "april": 4, "apr": 4, "may": 5, "june": 6, "jun": 6,
	"july": 7, "jul": 7, "august": 8, "aug": 8, "september": 9, "sep": 9, "sept": 9, "october": 10, "oct": 10,
	"november": 11, "nov": 11, "december": 12, "dec": 12,
}

var counts = map[string]int{
	"a": 1, "an": 1, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10,
	"eleven": 11, "twelve": 12, "couple": 2, "few": 3, "several": 3, "other": 2, "second": 2, "alternate": 2,
	"fifteen": 15, "twenty": 20, "thirty": 30, "forty": 40, "forty-five": 45, "sixty": 60, "ninety": 90,
}

var units = map[string]span{
	"day": {days: 1, known: true}, "days": {days: 1, known: true}, "night": {days: 1, known: true}, "nights": {days: 1, known: true},
	"evening": {days: 1, known: true}, "morning": {days: 1, known: true}, "afternoon": {days: 1, known: true},
	"week": {days: 7, known: true}, "weeks": {days: 7, known: true},
	"fortnight": {days: 14, known: true}, "fortnights": {days: 14, known: true},
	"month": {months: 1, known: true}, "months": {months: 1, known: true},
	"year": {months: 12, known: true}, "years": {months: 12, known: true},
	"hour": {known: true}, "hours": {known: true}, "hours'": {known: true}, "minute": {known: true}, "minutes": {known: true},
}

var joinedUnit = regexp.MustCompile(`^(\d+)(d|days?|w|wks?|weeks?|m|mths?|months?|hrs?|hours?|mins?|y|yrs?)$`)
var numbered = regexp.MustCompile(`^(\d+)(st|nd|rd|th)?$`)

var hyphenated = regexp.MustCompile(`^(\d+|two|three|four|six)-(weekly|monthly|yearly)$`)

var short = map[string]string{"d": "days", "w": "weeks", "m": "months", "y": "years", "weekly": "weeks", "monthly": "months", "yearly": "years"}

func split(text string) []string {
	if rest, ok := strings.CutPrefix(text, "mid-"); ok && rest != "" {
		return []string{"mid", rest}
	}
	if parts := hyphenated.FindStringSubmatch(text); parts != nil {
		return []string{parts[1], short[parts[2]]}
	}
	for _, mark := range []string{"-", "/"} {
		parts := strings.Split(text, mark)
		if len(parts) < 2 {
			continue
		}
		named := true
		for i, p := range parts {
			if fixed, ok := spellings[p]; ok {
				parts[i] = fixed
			}
			if _, isDay := weekdays[parts[i]]; !isDay {
				named = false
			}
		}
		if !named {
			continue
		}
		if mark == "-" && len(parts) == 2 {
			return []string{parts[0], "to", parts[1]}
		}
		return parts
	}
	return []string{text}
}

func lex(phrase string) []word {
	var out []word
	var texts []string
	for _, raw := range strings.Fields(strings.ToLower(phrase)) {
		text := strings.NewReplacer("’", "", "'", "", "‘", "").Replace(raw)
		text = strings.Trim(text, ".,;:!?()[]\"-–—")
		if fixed, ok := spellings[text]; ok {
			text = fixed
		}
		if text != "" {
			texts = append(texts, split(text)...)
		}
	}
	for _, text := range texts {
		if fixed, ok := spellings[text]; ok {
			text = fixed
		}
		if parts := joinedUnit.FindStringSubmatch(text); parts != nil {
			n, _ := strconv.Atoi(parts[1])
			unit := parts[2]
			if long, ok := short[unit]; ok {
				unit = long
			}
			if fixed, ok := spellings[unit]; ok {
				unit = fixed
			}
			out = append(out, word{text: parts[1], number: n, counted: true}, word{text: unit})
			continue
		}
		w := word{text: text}
		if parts := numbered.FindStringSubmatch(text); parts != nil {
			w.number, _ = strconv.Atoi(parts[1])
			w.counted, w.ordinal = true, parts[2] != ""
		} else if n, ok := counts[text]; ok {
			w.number, w.counted = n, true
		}
		out = append(out, w)
	}
	return out
}

func joined(ws []word) string {
	texts := make([]string, len(ws))
	for i, w := range ws {
		texts[i] = w.text
	}
	return " " + strings.Join(texts, " ") + " "
}

func has(sentence string, phrases ...string) bool {
	for _, phrase := range phrases {
		if strings.Contains(sentence, " "+phrase+" ") {
			return true
		}
	}
	return false
}
