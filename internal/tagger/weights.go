package tagger

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
)

type tensorInfo struct {
	DType   string `json:"dtype"`
	Shape   []int  `json:"shape"`
	Offsets [2]int `json:"data_offsets"`
}

type weights map[string]tensor

type tensor struct {
	shape []int
	data  []float32
}

func readWeights(path string) (weights, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(raw) < 8 {
		return nil, fmt.Errorf("%s: too short to be a safetensors file", path)
	}
	size := binary.LittleEndian.Uint64(raw[:8])
	if size > uint64(len(raw)-8) {
		return nil, fmt.Errorf("%s: header longer than the file", path)
	}
	var header map[string]json.RawMessage
	if err := json.Unmarshal(raw[8:8+size], &header); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	body := raw[8+size:]
	out := weights{}
	for name, described := range header {
		if name == "__metadata__" {
			continue
		}
		var info tensorInfo
		if err := json.Unmarshal(described, &info); err != nil {
			return nil, fmt.Errorf("%s: %s: %w", path, name, err)
		}
		count := 1
		for _, n := range info.Shape {
			count *= n
		}
		begin, end := info.Offsets[0], info.Offsets[1]
		if info.DType != "F32" || begin < 0 || end > len(body) || end-begin != 4*count {
			return nil, fmt.Errorf("%s: %s is not a whole float32 tensor", path, name)
		}
		data := make([]float32, count)
		for i := range data {
			data[i] = math.Float32frombits(binary.LittleEndian.Uint32(body[begin+4*i:]))
		}
		out[name] = tensor{shape: info.Shape, data: data}
	}
	return out, nil
}

func (w weights) take(name string, shape ...int) ([]float32, error) {
	t, ok := w[name]
	if !ok {
		return nil, fmt.Errorf("weights have no %s", name)
	}
	if len(t.shape) != len(shape) {
		return nil, fmt.Errorf("%s has shape %v, want %v", name, t.shape, shape)
	}
	for i := range shape {
		if t.shape[i] != shape[i] {
			return nil, fmt.Errorf("%s has shape %v, want %v", name, t.shape, shape)
		}
	}
	return t.data, nil
}
