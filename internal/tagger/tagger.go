package tagger

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const Nothing = "O"

type config struct {
	Layers    int              `json:"layers"`
	Heads     int              `json:"heads"`
	Width     int              `json:"width"`
	BlockSize int              `json:"block_size"`
	Unknown   int              `json:"unknown"`
	Tags      []string         `json:"tags"`
	Classes   map[string][]any `json:"classes"`
	Tokens    []string         `json:"tokens"`
	Merges    [][]string       `json:"merges"`
}

type Model struct {
	cfg        config
	tokens     *tokeniser
	token      []float32
	position   []float32
	blocks     []block
	final      norm
	tagHead    linear
	classHeads map[string]linear
}

type Reading struct {
	Words   []string
	Tags    []string
	Classes map[string]any
}

func Load(dir string) (*Model, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if err != nil {
		return nil, err
	}
	var cfg config
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Join(dir, "config.json"), err)
	}
	if cfg.Heads == 0 || cfg.Width%cfg.Heads != 0 {
		return nil, fmt.Errorf("width %d does not divide into %d heads", cfg.Width, cfg.Heads)
	}
	w, err := readWeights(filepath.Join(dir, "model.safetensors"))
	if err != nil {
		return nil, err
	}
	m := &Model{cfg: cfg, tokens: newTokeniser(cfg.Tokens, cfg.Merges, cfg.Unknown), classHeads: map[string]linear{}}
	take := func(name string, shape ...int) []float32 {
		data, takeErr := w.take(name, shape...)
		if takeErr != nil && err == nil {
			err = takeErr
		}
		return data
	}
	layer := func(name string, in, out int) linear {
		return linear{weight: take(name+".weight", out, in), bias: take(name+".bias", out), in: in, out: out}
	}
	normed := func(name string) norm {
		return norm{gain: take(name+".gain", cfg.Width), bias: take(name+".bias", cfg.Width)}
	}
	c := cfg.Width
	m.token = take("token_embedding.weight", len(cfg.Tokens), c)
	m.position = take("position_embedding.weight", cfg.BlockSize, c)
	for i := 0; i < cfg.Layers; i++ {
		p := fmt.Sprintf("blocks.%d.", i)
		m.blocks = append(m.blocks, block{
			norm1: normed(p + "layer_norm_1"), norm2: normed(p + "layer_norm_2"),
			qkv: layer(p+"attention.qkv_projection", c, 3*c), output: layer(p+"attention.output_projection", c, c),
			expand: layer(p+"mlp.expand", c, 4*c), projectBack: layer(p+"mlp.project_back", 4*c, c),
		})
	}
	m.final = normed("final_norm")
	m.tagHead = layer("tag_head", c, len(cfg.Tags))
	for name, values := range cfg.Classes {
		m.classHeads[name] = layer("class_heads."+name, c, len(values))
	}
	if err != nil {
		return nil, err
	}
	return m, nil
}

func (m *Model) scores(ids []int) (tags []float32, classes map[string][]float32) {
	width := m.cfg.Width
	x := make([]float32, len(ids)*width)
	for t, id := range ids {
		for i := 0; i < width; i++ {
			x[t*width+i] = m.token[id*width+i] + m.position[t*width+i]
		}
	}
	for _, b := range m.blocks {
		b.apply(x, m.cfg.Heads, width)
	}
	x = m.final.apply(x)
	sentence := make([]float32, width)
	for t := range ids {
		add(sentence, x[t*width:(t+1)*width])
	}
	for i := range sentence {
		sentence[i] /= float32(len(ids))
	}
	classes = map[string][]float32{}
	for name, head := range m.classHeads {
		classes[name] = head.apply(sentence)
	}
	return m.tagHead.apply(x), classes
}

func largest(scores []float32) int {
	best := 0
	for i, v := range scores {
		if v > scores[best] {
			best = i
		}
	}
	return best
}

func (m *Model) winner(votes []int) string {
	counts := make([]int, len(m.cfg.Tags))
	for _, vote := range votes {
		counts[vote]++
	}
	best, tied := 0, false
	for tag := 1; tag < len(counts); tag++ {
		switch {
		case counts[tag] > counts[best]:
			best, tied = tag, false
		case counts[tag] == counts[best]:
			tied = true
		}
	}
	if tied {
		return Nothing
	}
	return m.cfg.Tags[best]
}

func (m *Model) Read(sentence string) (Reading, error) {
	words, ids, lengths := m.tokens.encode(sentence)
	if len(ids) == 0 {
		return Reading{}, fmt.Errorf("nothing to read in %q", sentence)
	}
	if len(ids) > m.cfg.BlockSize {
		return Reading{}, fmt.Errorf("%d tokens is more than the model's %d", len(ids), m.cfg.BlockSize)
	}
	tagScores, classScores := m.scores(ids)
	picked := make([]int, len(ids))
	for t := range ids {
		picked[t] = largest(tagScores[t*len(m.cfg.Tags) : (t+1)*len(m.cfg.Tags)])
	}
	reading := Reading{Words: words, Tags: make([]string, len(words)), Classes: map[string]any{}}
	start := 0
	for i, length := range lengths {
		reading.Tags[i] = m.winner(picked[start : start+length])
		start += length
	}
	for name, scores := range classScores {
		reading.Classes[name] = m.cfg.Classes[name][largest(scores)]
	}
	return reading, nil
}
