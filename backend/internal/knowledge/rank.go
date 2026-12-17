package knowledge

import (
	"cmp"
	"slices"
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

const (
	candidateLimit = 32
	sourceLimit    = 6
	minSimilarity  = 0.785
)

type candidate struct {
	passage
	order int // immutable position in the tenant-scoped result
}

// Ties use lexical rank, then document order, including at the cutoff.
func lexicalOrder(a, b *candidate) int {
	if v := cmp.Compare(b.lexical, a.lexical); v != 0 {
		return v
	}
	return cmp.Compare(a.order, b.order)
}

func semanticOrder(a, b *candidate) int {
	if v := cmp.Compare(b.semantic, a.semantic); v != 0 {
		return v
	}
	return lexicalOrder(a, b)
}

type topCandidates struct {
	rows [candidateLimit]candidate
	n    int
}

type signal int

const (
	lexicalSignal signal = iota
	semanticSignal
)

func (s signal) value(c *candidate) float64 {
	if s == semanticSignal {
		return c.semantic
	}
	return c.lexical
}

func (s signal) compare(a, b *candidate) int {
	if s == semanticSignal {
		return semanticOrder(a, b)
	}
	return lexicalOrder(a, b)
}

func (t *topCandidates) offer(c candidate, s signal) {
	if t.n == candidateLimit && s.compare(&c, &t.rows[t.n-1]) >= 0 {
		return
	}
	at := sort.Search(t.n, func(i int) bool { return s.compare(&c, &t.rows[i]) < 0 })
	if t.n < candidateLimit {
		t.n++
	}
	copy(t.rows[at+1:t.n], t.rows[at:t.n-1])
	t.rows[at] = c
}

// A vector is consumed as soon as its row arrives. Only the two shortlists
// survive until reciprocal rank fusion, independent of the corpus size.
type ranking struct {
	lexical, semantic topCandidates
	count             int
}

func (r *ranking) add(p passage) {
	if p.semantic < minSimilarity {
		p.semantic = 0
	}
	p.score = 0
	c := candidate{passage: p, order: r.count}
	r.count++
	if p.lexical > 0 {
		r.lexical.offer(c, lexicalSignal)
	}
	if p.semantic > 0 {
		r.semantic.offer(c, semanticSignal)
	}
}

func (r *ranking) fused() []*candidate {
	byOrder := make(map[int]*candidate, r.lexical.n+r.semantic.n)
	for index, list := range [...]*topCandidates{lexicalSignal: &r.lexical, semanticSignal: &r.semantic} {
		rank := 0
		s := signal(index)
		for i := 0; i < list.n; i++ {
			c := &list.rows[i]
			if i == 0 || s.value(c) != s.value(&list.rows[i-1]) {
				rank = i + 1
			}
			if previous := byOrder[c.order]; previous != nil {
				c = previous
			} else {
				byOrder[c.order] = c
				c.score = 0
			}
			c.score += 1 / float64(10+rank)
		}
	}
	ranked := make([]*candidate, 0, len(byOrder))
	for _, c := range byOrder {
		ranked = append(ranked, c)
	}
	return ranked
}

func rerank(ranked []*candidate, question string, selectedCount int) []passage {
	terms := keywords(question)
	if len(terms) > 0 {
		for _, c := range ranked {
			c.score += 0.14 * coverage(c.Text, terms)
		}
	}
	slices.SortFunc(ranked, func(a, b *candidate) int {
		if v := cmp.Compare(b.score, a.score); v != 0 {
			return v
		}
		return semanticOrder(a, b)
	})
	return diverseSources(ranked, max(2, selectedCount))
}

func diverseSources(ranked []*candidate, limit int) []passage {
	// Reserve one slot per selected document, or two distinct documents for open searches.
	result := make([]passage, 0, sourceLimit)
	var rest [sourceLimit]passage
	n := 0
	seen, used := map[string]bool{}, map[string]bool{}
	for _, item := range ranked {
		if len(result) == sourceLimit || (len(result) >= limit && len(result)+n >= sourceLimit) {
			break
		}
		if item.Text != "" {
			key := item.DocumentID + "\x00" + strings.Join(strings.Fields(item.Text), " ")
			if seen[key] {
				continue
			}
			seen[key] = true
		}
		if used[item.DocumentID] || len(result) >= limit {
			if n < sourceLimit {
				rest[n] = item.passage
				n++
			}
			continue
		}
		used[item.DocumentID] = true
		result = append(result, item.passage)
	}
	return append(result, rest[:min(n, sourceLimit-len(result))]...)
}

// Overview sampling is independent of the query. Always include both ends.
func overview(items []passage) []passage {
	if len(items) <= 8 {
		return items
	}
	result := make([]passage, 8)
	for i := range result {
		result[i] = items[i*(len(items)-1)/7]
	}
	return result
}

func keyword(word string) string {
	switch word {
	case "сколько", "какой", "какие", "когда", "какая", "каких", "через", "после", "сравни", "время", "течение":
		return ""
	}
	count := 0
	for i := range word {
		if count == 5 {
			return word[:i]
		}
		count++
	}
	if count < 4 {
		return ""
	}
	return word
}

func separator(r rune) bool        { return !unicode.IsLetter(r) }
func normalize(text string) string { return strings.ToLower(strings.ReplaceAll(text, "ё", "е")) }

func keywords(text string) map[string]bool {
	terms := map[string]bool{}
	for word := range strings.FieldsFuncSeq(normalize(text), separator) {
		if key := keyword(word); key != "" {
			terms[key] = true
		}
	}
	return terms
}

func coverage(text string, query map[string]bool) float64 {
	best := 0
	seen := map[string]bool{}
	// Reuse a single set across sentences and keep only words from the query.
	for line := range strings.FieldsFuncSeq(normalize(text), func(r rune) bool { return strings.ContainsRune(".!?\n", r) }) {
		clear(seen)
		for word := range strings.FieldsFuncSeq(line, separator) {
			if key := keyword(word); query[key] {
				seen[key] = true
			}
		}
		best = max(best, len(seen))
		if best == len(query) {
			return 1
		}
	}
	return float64(best) / float64(len(query))
}
