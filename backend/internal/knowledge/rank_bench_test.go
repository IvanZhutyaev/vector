package knowledge

import (
	"fmt"
	"testing"
)

// Keep the input copy in the measurement for comparison with the original in-place sorts.
func BenchmarkRetrieve(b *testing.B) {
	for _, n := range []int{32, 256, 1024} {
		b.Run(fmt.Sprintf("passages-%d", n), func(b *testing.B) {
			corpus := make([]passage, n)
			for i := range corpus {
				corpus[i] = passage{
					DocumentID: fmt.Sprintf("doc-%02d", i%16), Seq: i / 16,
					Text:    fmt.Sprintf("Склад проверяет состояние товара за %d часов после регистрации заявки.", i+1),
					lexical: float64((i*17)%97) / 97, semantic: float64((i*23)%101) / 101,
				}
			}
			items := make([]passage, n)
			b.ReportAllocs()
			for b.Loop() {
				copy(items, corpus)
				if hits := retrieve(items, "Сколько часов склад проверяет состояние товара?"); len(hits) != 6 {
					b.Fatalf("expected 6 passages, got %d", len(hits))
				}
			}
		})
	}
}
