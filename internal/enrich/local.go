package enrich

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/cameronpyne-smith/ordo/internal/recur"
	"github.com/cameronpyne-smith/ordo/internal/store"
	"github.com/cameronpyne-smith/ordo/internal/tagger"
	"github.com/cameronpyne-smith/ordo/internal/when"
)

const (
	tagDue   = "due"
	tagStart = "start"
	tagRecur = "recur"
)

type Tagger interface {
	Read(sentence string) (tagger.Reading, error)
}

type Local struct {
	tagger Tagger
	log    *slog.Logger
}

func NewLocal(dir string, log *slog.Logger) (*Local, error) {
	model, err := tagger.Load(dir)
	if err != nil {
		return nil, err
	}
	return &Local{tagger: model, log: log}, nil
}

func (l *Local) Read(ctx context.Context, t *store.Task) (store.Inference, error) {
	reading, err := l.tagger.Read(t.Title)
	if err != nil {
		l.log.Warn("task cannot be read by the local model", "id", t.ID, "error", err)
		return store.Inference{ReadTitle: t.Title}, nil
	}
	return inferred(reading, t, store.Now(), l.log), nil
}

func phrase(reading tagger.Reading, tag string) string {
	var words []string
	for i, word := range reading.Words {
		if reading.Tags[i] == tag {
			words = append(words, word)
		}
	}
	return strings.Join(words, " ")
}

func class(reading tagger.Reading, name string) string {
	text, _ := reading.Classes[name].(string)
	return text
}

func inferred(reading tagger.Reading, t *store.Task, today time.Time, log *slog.Logger) store.Inference {
	in := store.Inference{ReadTitle: t.Title}
	switch d := store.Difficulty(class(reading, "difficulty")); d {
	case store.DifficultyLow, store.DifficultyMedium, store.DifficultyHigh:
		in.Difficulty = d
	}
	switch p := store.Priority(class(reading, "priority")); p {
	case store.PriorityLow, store.PriorityNormal, store.PriorityHigh:
		in.Priority = p
	}
	if minutes, ok := reading.Classes["minutes"].(float64); ok && minutes > 0 && minutes <= maxEstimate {
		in.Estimate = int(minutes)
	}

	resolved := map[string]bool{}
	if said := phrase(reading, tagRecur); said != "" {
		kind := class(reading, "recur_kind")
		if kind == "" {
			kind = recur.KindEvery
		}
		if rule, ok := when.Rule(kind, said); !ok {
			log.Warn("no schedule could be worked out", "id", t.ID, "phrase", said)
		} else if rule, err := recur.Normalise(kind, rule); err != nil {
			log.Warn("worked out an unusable schedule", "id", t.ID, "phrase", said, "rule", rule, "error", err)
		} else {
			in.RecurKind, in.RecurRule = store.RecurKind(kind), rule
			resolved[tagRecur] = true
		}
	}
	if in.RecurKind == "" {
		for tag, into := range map[string]*string{tagDue: &in.Due, tagStart: &in.Start} {
			said := phrase(reading, tag)
			if said == "" {
				continue
			}
			date, ok := when.Date(said, today)
			if !ok {
				log.Warn("no date could be worked out", "id", t.ID, "phrase", said)
				continue
			}
			*into = date.Format(store.DateFormat)
			resolved[tag] = true
		}
	}

	var kept []string
	for i, word := range reading.Words {
		if !resolved[reading.Tags[i]] {
			kept = append(kept, word)
		}
	}
	if len(kept) > 0 && len(kept) < len(reading.Words) {
		in.Title = tidy(strings.Join(kept, " "), t.Title)
	}
	return in
}
