package tagger

import "math"

type linear struct {
	weight, bias []float32
	in, out      int
}

func (l linear) apply(x []float32) []float32 {
	rows := len(x) / l.in
	y := make([]float32, rows*l.out)
	for r := 0; r < rows; r++ {
		input := x[r*l.in : (r+1)*l.in]
		for o := 0; o < l.out; o++ {
			row := l.weight[o*l.in : (o+1)*l.in]
			sum := l.bias[o]
			for i, v := range input {
				sum += v * row[i]
			}
			y[r*l.out+o] = sum
		}
	}
	return y
}

type norm struct{ gain, bias []float32 }

const epsilon = 1e-5

func (n norm) apply(x []float32) []float32 {
	width := len(n.gain)
	y := make([]float32, len(x))
	for r := 0; r < len(x)/width; r++ {
		row := x[r*width : (r+1)*width]
		var mean float32
		for _, v := range row {
			mean += v
		}
		mean /= float32(width)
		var variance float32
		for _, v := range row {
			variance += (v - mean) * (v - mean)
		}
		scale := 1 / float32(math.Sqrt(float64(variance/float32(width)+epsilon)))
		for i, v := range row {
			y[r*width+i] = (v-mean)*scale*n.gain[i] + n.bias[i]
		}
	}
	return y
}

type block struct {
	norm1, norm2        norm
	qkv, output         linear
	expand, projectBack linear
}

func gelu(x []float32) {
	scale := math.Sqrt(2 / math.Pi)
	for i, v := range x {
		f := float64(v)
		x[i] = float32(0.5 * f * (1 + math.Tanh(scale*(f+0.044715*f*f*f))))
	}
}

func (b block) attention(x []float32, heads, width int) []float32 {
	length := len(x) / width
	headWidth := width / heads
	qkv := b.qkv.apply(x)
	mixed := make([]float32, len(x))
	scores := make([]float64, length)
	root := math.Sqrt(float64(headWidth))
	for h := 0; h < heads; h++ {
		for t := 0; t < length; t++ {
			query := qkv[t*3*width+h*headWidth:][:headWidth]
			largest := math.Inf(-1)
			for s := 0; s < length; s++ {
				key := qkv[s*3*width+width+h*headWidth:][:headWidth]
				var dot float32
				for i, q := range query {
					dot += q * key[i]
				}
				scores[s] = float64(dot) / root
				largest = math.Max(largest, scores[s])
			}
			var total float64
			for s := range scores {
				scores[s] = math.Exp(scores[s] - largest)
				total += scores[s]
			}
			out := mixed[t*width+h*headWidth:][:headWidth]
			for s := 0; s < length; s++ {
				weight := float32(scores[s] / total)
				value := qkv[s*3*width+2*width+h*headWidth:][:headWidth]
				for i, v := range value {
					out[i] += weight * v
				}
			}
		}
	}
	return b.output.apply(mixed)
}

func add(x, y []float32) {
	for i, v := range y {
		x[i] += v
	}
}

func (b block) apply(x []float32, heads, width int) {
	add(x, b.attention(b.norm1.apply(x), heads, width))
	hidden := b.expand.apply(b.norm2.apply(x))
	gelu(hidden)
	add(x, b.projectBack.apply(hidden))
}
