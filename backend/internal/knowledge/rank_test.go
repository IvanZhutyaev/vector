package knowledge

import "testing"

func TestHybridRanking(t *testing.T) {
	items := []passage{{Seq: 1, lexical: .5}, {Seq: 2, semantic: .89}, {Seq: 3, semantic: .85, lexical: .3}, {Seq: 4, semantic: .59}}
	best := retrieve(items, false, "")
	if len(best) != 3 || best[0].Seq != 3 {
		t.Fatalf("unexpected ranking %+v", best)
	}
	if len(retrieve([]passage{{semantic: .6}}, false, "")) != 0 {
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
	rows := retrieve(items, true, "")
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
	hits := retrieve(items, false, "Как склад проверяет состояние товара?")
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
	hits := retrieve(items, false, "", "a", "b", "c")
	if len(hits) != 6 || hits[2].DocumentID != "c" {
		t.Fatal(hits)
	}
}
