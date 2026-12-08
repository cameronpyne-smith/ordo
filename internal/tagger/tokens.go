package tagger

import "strings"

type pair struct{ left, right string }

type tokeniser struct {
	ranks   map[pair]int
	ids     map[string]int
	unknown int
}

func newTokeniser(tokens []string, merges [][]string, unknown int) *tokeniser {
	t := &tokeniser{ranks: make(map[pair]int, len(merges)), ids: make(map[string]int, len(tokens)), unknown: unknown}
	for rank, m := range merges {
		t.ranks[pair{m[0], m[1]}] = rank
	}
	for id, token := range tokens {
		t.ids[token] = id
	}
	return t
}

func (t *tokeniser) pieces(word string) []string {
	parts := []string{" "}
	for _, r := range word {
		parts = append(parts, string(r))
	}
	for len(parts) > 1 {
		best, bestRank := pair{}, len(t.ranks)
		for i := 0; i+1 < len(parts); i++ {
			if rank, ok := t.ranks[pair{parts[i], parts[i+1]}]; ok && rank < bestRank {
				best, bestRank = pair{parts[i], parts[i+1]}, rank
			}
		}
		if bestRank == len(t.ranks) {
			break
		}
		merged := parts[:0:0]
		for i := 0; i < len(parts); i++ {
			if i+1 < len(parts) && parts[i] == best.left && parts[i+1] == best.right {
				merged = append(merged, best.left+best.right)
				i++
			} else {
				merged = append(merged, parts[i])
			}
		}
		parts = merged
	}
	return parts
}

func (t *tokeniser) encodeWord(word string) []int {
	parts := t.pieces(word)
	ids := make([]int, len(parts))
	for i, part := range parts {
		id, ok := t.ids[part]
		if !ok {
			id = t.unknown
		}
		ids[i] = id
	}
	return ids
}

func (t *tokeniser) encode(sentence string) (words []string, ids []int, lengths []int) {
	words = strings.Fields(sentence)
	for _, word := range words {
		wordIDs := t.encodeWord(word)
		ids = append(ids, wordIDs...)
		lengths = append(lengths, len(wordIDs))
	}
	return words, ids, lengths
}
