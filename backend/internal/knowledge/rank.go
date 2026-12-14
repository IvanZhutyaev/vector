package knowledge

import "sort"

type passage struct {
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

func retrieve(items []passage, analysis bool) []passage {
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
	sort.SliceStable(items, func(i, j int) bool { return items[i].score > items[j].score })
	result := []passage{}
	for _, item := range items {
		if item.score <= 0 || len(result) >= 6 {
			break
		}
		result = append(result, item)
	}
	return result
}
