package knowledge

import "testing"

func TestHybridRanking(t *testing.T) {
	items := []passage{{Seq: 1, lexical: .5}, {Seq: 2, semantic: .89}, {Seq: 3, semantic: .85, lexical: .3}, {Seq: 4, semantic: .59}}
	best := retrieve(items, "")
	if len(best) != 3 || best[0].Seq != 3 {
		t.Fatalf("unexpected ranking %+v", best)
	}
	if len(retrieve([]passage{{semantic: .6}}, "")) != 0 {
		t.Fatal("unrelated match")
	}
	if dot([]float32{1, 1}, []float32{1}) != 0 {
		t.Fatal("incompatible dimensions")
	}
}
func TestOverviewPreservesEndsAndOrder(t *testing.T) {
	items := make([]passage, 45)
	for i := range items {
		items[i].Seq = i
	}
	rows := overview(items)
	if len(rows) != 8 || rows[0].Seq != 0 || rows[7].Seq != 44 {
		t.Fatal(rows)
	}
	for i := 1; i < len(rows); i++ {
		if rows[i-1].Seq >= rows[i].Seq {
			t.Fatal(rows)
		}
	}
}

func TestRerankCoverageAndDiversity(t *testing.T) {
	items := []passage{
		{DocumentID: "a", Seq: 1, Text: "Склад, склад, склад.", lexical: .98},
		{DocumentID: "a", Seq: 2, Text: "Склад проверяет состояние товара.", lexical: .5},
		{DocumentID: "a", Seq: 3, Text: "Склад проверяет состояние товара.", lexical: .5},
		{DocumentID: "b", Seq: 1, Text: "Склад отгружает товар.", lexical: .2},
	}
	hits := retrieve(items, "Как склад проверяет состояние товара?")
	if len(hits) != 3 || hits[0].Seq != 2 || hits[1].DocumentID != "b" || hits[2].Seq != 1 {
		t.Fatal(hits)
	}
}

func TestSelectedDocumentsGetIndependentSlots(t *testing.T) {
	items := []passage{{DocumentID: "a", Text: "first", lexical: 1}, {DocumentID: "b", Text: "second", lexical: .5}}
	for n := 0; n < 6; n++ {
		items = append(items, passage{DocumentID: "a", Text: string(rune('x' + n)), lexical: .4})
	}
	items = append(items, passage{DocumentID: "c", Text: "third", lexical: .3})
	hits := retrieve(items, "", "a", "b", "c")
	if len(hits) != 6 || hits[2].DocumentID != "c" {
		t.Fatal(hits)
	}
}

func retrieve(items []passage, question string, selected ...string) []passage {
	var r ranking
	for _, p := range items {
		r.add(p)
	}
	return rerank(r.fused(), question, len(selected))
}

func TestShortlistTiesAndFusion(t *testing.T) {
	var r ranking
	for i := 0; i < candidateLimit+10; i++ {
		r.add(passage{Seq: i, lexical: .5, semantic: minSimilarity})
	}
	// A later high lexical score also wins the semantic tie.
	r.add(passage{Seq: 100, lexical: 1, semantic: minSimilarity})
	rows := r.fused()
	if len(rows) != candidateLimit {
		t.Fatalf("expected exactly one entry per passage, got %d", len(rows))
	}
	hits := rerank(rows, "", 0)
	if len(hits) != sourceLimit || hits[0].Seq != 100 || hits[0].score != 2.0/11 {
		t.Fatalf("invalid top hit: %+v", hits)
	}
	for i := 1; i < len(hits); i++ {
		if hits[i].Seq != i-1 || hits[i].score != 1.0/12+1.0/11 {
			t.Fatalf("unstable order or rank for tie: %+v", hits)
		}
	}
}

func TestIndependentShortlistsKeepSemanticOnlySources(t *testing.T) {
	var r ranking
	for i := 0; i < 3200; i++ {
		r.add(passage{DocumentID: "a", Seq: i, lexical: 1, semantic: minSimilarity - .001})
	}
	for i := 0; i < 100; i++ {
		r.add(passage{DocumentID: "b", Seq: i, semantic: 1})
	}
	rows := r.fused()
	if len(rows) != 2*candidateLimit {
		t.Fatalf("unexpected shortlist size %d", len(rows))
	}
	hits := rerank(rows, "", 0)
	if hits[0].DocumentID != "b" || hits[1].DocumentID != "a" {
		t.Fatalf("wrong tie order or diversity: %+v", hits)
	}
}

func TestCoverageCountsEachTermOncePerSentence(t *testing.T) {
	terms := keywords("Как склад проверяет состояние товара?")
	if got := coverage("Склад склад склад. Проверяют состояние товара.", terms); got != .75 {
		t.Fatalf("unrelated sentences or repeated words inflated coverage: %f", got)
	}
}
