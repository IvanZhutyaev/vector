package knowledge

import "testing"

func TestHybridRanking(t *testing.T) {
	items := []passage{{Seq: 1, lexical: .5}, {Seq: 2, semantic: .89}, {Seq: 3, semantic: .85, lexical: .3}, {Seq: 4, semantic: .59}}
	best := retrieve(items, false)
	if len(best) != 3 || best[0].Seq != 3 {
		t.Fatalf("unexpected ranking %+v", best)
	}
	if len(retrieve([]passage{{semantic: .6}}, false)) != 0 {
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
	rows := retrieve(items, true)
	if len(rows) != 8 || rows[0].Seq != 0 || rows[7].Seq != 44 {
		t.Fatal(rows)
	}
	for i := 1; i < len(rows); i++ {
		if rows[i-1].Seq >= rows[i].Seq {
			t.Fatal(rows)
		}
	}
}
