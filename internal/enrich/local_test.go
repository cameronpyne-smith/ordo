package enrich

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/cameronpyne-smith/ordo/internal/store"
	"github.com/cameronpyne-smith/ordo/internal/tagger"
)

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

var aTuesday = time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)

func read(sentence, tags string, classes map[string]any) tagger.Reading {
	if classes == nil {
		classes = map[string]any{}
	}
	return tagger.Reading{Words: strings.Fields(sentence), Tags: strings.Fields(tags), Classes: classes}
}

func infer(sentence, tags string, classes map[string]any) store.Inference {
	return inferred(read(sentence, tags, classes), &store.Task{ID: 1, Title: sentence}, aTuesday, quiet)
}

func TestADuePhraseBecomesADateAndLeavesTheTitle(t *testing.T) {
	in := infer("Chase the plumber on Thursday about the quote", "O O O due due O O O", nil)
	if in.Due != "2026-12-10" || in.Title != "Chase the plumber about the quote" {
		t.Errorf("due %q title %q", in.Due, in.Title)
	}
}

func TestAPhraseAtTheFrontKeepsTheCapital(t *testing.T) {
	in := infer("By Friday, renew the passport", "due due O O O", nil)
	if in.Due != "2026-12-11" || in.Title != "Renew the passport" {
		t.Errorf("due %q title %q", in.Due, in.Title)
	}
}

func TestAStartAndADueAreBothKept(t *testing.T) {
	in := infer("Paint the fence from Monday by the 20th", "O O O start start due due due", nil)
	if in.Start != "2026-12-14" || in.Due != "2026-12-20" || in.Title != "Paint the fence" {
		t.Errorf("start %q due %q title %q", in.Start, in.Due, in.Title)
	}
}

func TestAScheduleBecomesARuleAndCarriesNoDate(t *testing.T) {
	in := infer("Put the bins out every Tuesday", "O O O O recur recur", map[string]any{"recur_kind": "every"})
	if in.RecurKind != "every" || in.RecurRule != "weekly on tue" || in.Due != "" || in.Title != "Put the bins out" {
		t.Errorf("kind %q rule %q due %q title %q", in.RecurKind, in.RecurRule, in.Due, in.Title)
	}
}

func TestAnIntervalAfterTheLastTime(t *testing.T) {
	in := infer("Descale the kettle 6 weeks after the last time", "O O O recur recur recur recur recur recur", map[string]any{"recur_kind": "after"})
	if in.RecurKind != "after" || in.RecurRule != "6w" || in.Title != "Descale the kettle" {
		t.Errorf("kind %q rule %q title %q", in.RecurKind, in.RecurRule, in.Title)
	}
}

func TestAScheduleWordsWithNoKindAreReadAsEvery(t *testing.T) {
	in := infer("Daily take the vitamins", "recur O O O", map[string]any{"recur_kind": ""})
	if in.RecurKind != "every" || in.RecurRule != "daily" || in.Title != "Take the vitamins" {
		t.Errorf("kind %q rule %q title %q", in.RecurKind, in.RecurRule, in.Title)
	}
}

func TestAPhraseThatGivesNoDateStaysInTheTitle(t *testing.T) {
	in := infer("Hand over the notes before the audit", "O O O O due due due", nil)
	if in.Due != "" || in.Title != "" {
		t.Errorf("due %q title %q", in.Due, in.Title)
	}
}

func TestAScheduleTheRulesCannotSayStaysInTheTitle(t *testing.T) {
	in := infer("Go to the gym 3x weekly", "O O O O recur recur", map[string]any{"recur_kind": "every"})
	if in.RecurKind != "" || in.RecurRule != "" || in.Title != "" {
		t.Errorf("kind %q rule %q title %q", in.RecurKind, in.RecurRule, in.Title)
	}
}

func TestOnlyTheResolvedPhraseIsCut(t *testing.T) {
	in := infer("Book the venue before the launch by Friday", "O O O start start start due due", nil)
	if in.Due != "2026-12-11" || in.Start != "" || in.Title != "Book the venue before the launch" {
		t.Errorf("due %q start %q title %q", in.Due, in.Start, in.Title)
	}
}

func TestATitleThatIsAllDateIsLeftWhole(t *testing.T) {
	in := infer("Tomorrow", "due", nil)
	if in.Due != "2026-12-09" || in.Title != "" {
		t.Errorf("due %q title %q", in.Due, in.Title)
	}
}

func TestClassesFillDifficultyPriorityAndEstimate(t *testing.T) {
	in := infer("File the tax return", "O O O O", map[string]any{"difficulty": "high", "priority": "high", "minutes": float64(120), "recur_kind": ""})
	if in.Difficulty != store.DifficultyHigh || in.Priority != store.PriorityHigh || in.Estimate != 120 {
		t.Errorf("difficulty %q priority %q estimate %d", in.Difficulty, in.Priority, in.Estimate)
	}
	if in.Title != "" || in.ReadTitle != "File the tax return" {
		t.Errorf("title %q read %q", in.Title, in.ReadTitle)
	}
}

func TestAnUnknownClassIsDropped(t *testing.T) {
	in := infer("File the tax return", "O O O O", map[string]any{"difficulty": "extreme", "priority": 3, "minutes": float64(0)})
	if in.Difficulty != "" || in.Priority != "" || in.Estimate != 0 {
		t.Errorf("difficulty %q priority %q estimate %d", in.Difficulty, in.Priority, in.Estimate)
	}
}

type fixedTagger struct {
	reading tagger.Reading
	err     error
}

func (f fixedTagger) Read(string) (tagger.Reading, error) { return f.reading, f.err }

func TestASentenceTheModelCannotReadIsMarkedReadWithNothingInferred(t *testing.T) {
	local := &Local{tagger: fixedTagger{err: errors.New("too long")}, log: quiet}
	in, err := local.Read(context.Background(), &store.Task{ID: 1, Title: "a very long task"})
	if err != nil || !in.Empty() || in.ReadTitle != "a very long task" {
		t.Errorf("inference %+v error %v", in, err)
	}
}

func TestTheWorkerEnrichesThroughALocalReader(t *testing.T) {
	st, err := store.Open(t.TempDir() + "/ordo.db")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	task, err := st.Create(&store.Task{Title: "Put the bins out every Tuesday"})
	if err != nil {
		t.Fatal(err)
	}
	local := &Local{tagger: fixedTagger{reading: read("Put the bins out every Tuesday", "O O O O recur recur", map[string]any{"recur_kind": "every", "difficulty": "low"})}, log: quiet}
	w := NewWith(st, local, quiet)
	if err := w.enrich(context.Background(), task.ID); err != nil {
		t.Fatal(err)
	}
	after, _ := st.Get(task.ID)
	if after.RecurRule != "weekly on tue" || after.Title != "Put the bins out" || after.Difficulty != store.DifficultyLow {
		t.Errorf("rule %q title %q difficulty %q", after.RecurRule, after.Title, after.Difficulty)
	}
}
