package knowledge

import (
	"sort"
	"strings"
	"unicode"
)

type passage struct {
	Version                  int    `json:"version"`
	DocumentID               string `json:"document_id"`
	Title                    string `json:"title"`
	Seq                      int    `json:"seq"`
	Location                 string `json:"location"`
	Text                     string `json:"text"`
	lexical, semantic, score float64
}

// The encoder normalizes both vectors, so their dot product is cosine similarity.
func dot(a, b []float32) float64 {
	if len(a) != len(b) {
		return 0
	}
	var v float64
	for i, x := range a {
		v += float64(x) * float64(b[i])
	}
	return v
}

func retrieve(items []passage, analysis bool, question string, selected ...string) []passage {
	if analysis {
		// Preserve the single document's order. Explicitly expose sampling in the response.
		if len(items) <= 8 {
			return items
		}
		result := make([]passage, 8)
		for i := range result {
			result[i] = items[i*(len(items)-1)/7]
		}
		return result
	}
	// Reciprocal rank fusion, ignoring weak semantic hits and absent lexical hits.
	for i := range items {
		items[i].score = 0
	}
	for _, value := range []func(passage) float64{
		func(p passage) float64 { return p.lexical },
		func(p passage) float64 {
			if p.semantic < 0.785 {
				return 0
			}
			return p.semantic
		},
	} {
		sort.SliceStable(items, func(i, j int) bool { return value(items[i]) > value(items[j]) })
		rank := 0
		for i, item := range items {
			if value(item) <= 0 || i >= 32 {
				break
			}
			if i == 0 || value(item) != value(items[i-1]) {
				rank = i + 1
			}
			items[i].score += 1 / float64(10+rank)
		}
	}
	// Re-rank only fused candidates. Reward broad coverage within one sentence,
	// so repeated mentions of a single query word do not dominate.
	terms := keywords(question)
	for i, item := range items {
		if item.score > 0 && len(terms) > 0 {
			items[i].score += 0.14 * coverage(item.Text, terms)
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].score > items[j].score })
	// Give each explicitly selected document one slot if it has a hit.
	// For open searches reserve only two slots, then preserve relevance order.
	limit := max(2, len(selected))
	result, rest := []passage{}, []passage{}
	seen, used := map[string]bool{}, map[string]bool{}
	for _, item := range items {
		if item.score <= 0 || len(result) == 6 {
			break
		}
		key := item.DocumentID + "\x00" + strings.Join(strings.Fields(item.Text), " ")
		if seen[key] && item.Text != "" {
			continue
		}
		seen[key] = true
		if used[item.DocumentID] || len(result) >= limit {
			rest = append(rest, item)
			continue
		}
		used[item.DocumentID] = true
		result = append(result, item)
	}
	result = append(result, rest[:min(len(rest), 6-len(result))]...)
	return result
}

func keywords(text string) map[string]bool {
	terms := map[string]bool{}
	for _, word := range strings.FieldsFunc(strings.ToLower(strings.ReplaceAll(text, "ё", "е")), func(r rune) bool { return !unicode.IsLetter(r) }) {
		switch word {
		case "сколько", "какой", "какие", "когда", "какая", "каких", "через", "после", "сравни", "время", "течение":
			continue
		}
		chars := []rune(word)
		if len(chars) >= 4 {
			terms[string(chars[:min(5, len(chars))])] = true
		}
	}
	return terms
}

func coverage(text string, query map[string]bool) float64 {
	best := 0
	for _, line := range strings.FieldsFunc(text, func(r rune) bool { return strings.ContainsRune(".!?\n", r) }) {
		n := 0
		for word := range keywords(line) {
			if query[word] {
				n++
			}
		}
		best = max(best, n)
	}
	return float64(best) / float64(len(query))
}
