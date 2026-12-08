package tagger

import (
	"bufio"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"
)

type example struct {
	Task    string               `json:"task"`
	IDs     []int                `json:"ids"`
	Tags    [][]float32          `json:"tags"`
	Classes map[string][]float32 `json:"classes"`
}

func examples(t *testing.T, dir string) []example {
	t.Helper()
	file, err := os.Open(filepath.Join(dir, "parity.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var out []example
	lines := bufio.NewScanner(file)
	lines.Buffer(make([]byte, 1<<20), 1<<24)
	for lines.Scan() {
		var e example
		if err := json.Unmarshal(lines.Bytes(), &e); err != nil {
			t.Fatal(err)
		}
		out = append(out, e)
	}
	return out
}

func close(a, b float32) bool {
	return math.Abs(float64(a-b)) < 2e-4*(1+math.Abs(float64(b)))
}

func matchesPython(t *testing.T, dir string) {
	t.Helper()
	m, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	cases := examples(t, dir)
	if len(cases) == 0 {
		t.Fatal("no examples to compare with")
	}
	for _, e := range cases {
		_, ids, _ := m.tokens.encode(e.Task)
		if len(ids) != len(e.IDs) {
			t.Fatalf("%q: %d tokens, python made %d", e.Task, len(ids), len(e.IDs))
		}
		for i := range ids {
			if ids[i] != e.IDs[i] {
				t.Fatalf("%q: token %d is %d, python made %d", e.Task, i, ids[i], e.IDs[i])
			}
		}
		tags, classes := m.scores(ids)
		for i, row := range e.Tags {
			for j, want := range row {
				if got := tags[i*len(row)+j]; !close(got, want) {
					t.Fatalf("%q: tag score %d,%d is %v, python gave %v", e.Task, i, j, got, want)
				}
			}
		}
		for name, row := range e.Classes {
			for j, want := range row {
				if got := classes[name][j]; !close(got, want) {
					t.Fatalf("%q: %s score %d is %v, python gave %v", e.Task, name, j, got, want)
				}
			}
		}
	}
}

func TestScoresMatchThePythonModel(t *testing.T) {
	matchesPython(t, filepath.Join("testdata", "tiny"))
}

func TestScoresOfTheRealModelMatchPython(t *testing.T) {
	dir := os.Getenv("ORDO_TAGGER_MODEL")
	if dir == "" {
		t.Skip("ORDO_TAGGER_MODEL names no model directory")
	}
	matchesPython(t, dir)
}

func TestEveryWordGetsOneTag(t *testing.T) {
	m, err := Load(filepath.Join("testdata", "tiny"))
	if err != nil {
		t.Fatal(err)
	}
	reading, err := m.Read("Pay the   plumber by Friday")
	if err != nil {
		t.Fatal(err)
	}
	if len(reading.Words) != 5 || len(reading.Tags) != 5 {
		t.Fatalf("got %d words and %d tags, want 5 of each", len(reading.Words), len(reading.Tags))
	}
	for _, name := range []string{"difficulty", "priority", "minutes", "recur_kind"} {
		if _, ok := reading.Classes[name]; !ok {
			t.Errorf("no %s in the reading", name)
		}
	}
}

func TestAnEmptyOrOverlongSentenceIsRefused(t *testing.T) {
	m, err := Load(filepath.Join("testdata", "tiny"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.Read("   "); err == nil {
		t.Error("an empty sentence was read")
	}
	long := ""
	for i := 0; i < 200; i++ {
		long += "word "
	}
	if _, err := m.Read(long); err == nil {
		t.Error("a sentence longer than the block was read")
	}
}

func TestATieBetweenTheTokensOfAWordMarksNothing(t *testing.T) {
	m := &Model{cfg: config{Tags: []string{"O", "due", "start", "recur"}}}
	if got := m.winner([]int{1, 2}); got != Nothing {
		t.Errorf("a tie gave %q", got)
	}
	if got := m.winner([]int{1, 1, 2}); got != "due" {
		t.Errorf("two votes for due gave %q", got)
	}
	if got := m.winner([]int{0, 1}); got != Nothing {
		t.Errorf("a tie with nothing gave %q", got)
	}
}

func TestAMissingWeightIsReported(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"config.json"} {
		raw, _ := os.ReadFile(filepath.Join("testdata", "tiny", name))
		os.WriteFile(filepath.Join(dir, name), raw, 0o644)
	}
	header := []byte("{}")
	file := append([]byte{byte(len(header)), 0, 0, 0, 0, 0, 0, 0}, header...)
	os.WriteFile(filepath.Join(dir, "model.safetensors"), file, 0o644)
	if _, err := Load(dir); err == nil {
		t.Error("a model with no weights loaded")
	}
}
