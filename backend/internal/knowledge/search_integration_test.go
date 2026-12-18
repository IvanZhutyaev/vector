//go:build integration

package knowledge

import (
	"testing"

	"github.com/IvanZhutyaev/vector/backend/internal/aiclient"
	"github.com/IvanZhutyaev/vector/backend/internal/testdb"
)

func TestSearchSnapshot(t *testing.T) {
	ctx := t.Context()
	db := testdb.Open(t)
	owner, company := testdb.Company(t, db)
	other, otherCompany := testdb.Company(t, db)
	s := scope{db, owner, company}
	foreign := scope{db, other, otherCompany}

	save := func(s scope, title, encoder string, chunks ...aiclient.Chunk) document {
		t.Helper()
		d, err := s.save(ctx, title, title, aiclient.Index{Encoder: encoder, Chunks: chunks}, "", 0)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	text := func(body string, v ...float32) aiclient.Chunk {
		return aiclient.Chunk{Part: aiclient.Part{Location: "Страница 1", Text: body}, Vector: v}
	}
	const question = "Возврат"
	const semantic = "Обратная доставка товара."
	a := save(s, "Первый", "a", text(semantic, 1, 0), text("Возврат на склад.", 0, 1))
	b := save(s, "Второй", "b", text("Несовместимый вектор.", 1, 0))
	secret := save(foreign, "Чужой", "a", text("Возврат.", 1, 0))
	search := func(s scope, id, question string, v aiclient.Vector, ids ...string) searchResult {
		t.Helper()
		got, err := s.search(ctx, id, question, v, ids...)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	lexical := aiclient.Vector{Encoder: "lexical"}
	hybrid := aiclient.Vector{Encoder: "a", Values: []float32{1, 0}}
	for _, v := range []aiclient.Vector{lexical, hybrid} {
		for _, got := range []searchResult{
			search(s, secret.ID, question, v),
			search(s, "", question, v, a.ID, secret.ID),
			search(scope{db, owner, otherCompany}, "", question, v),
			search(scope{db, other, company}, "", question, v),
		} {
			if got.total != 0 || len(got.hits) != 0 || got.hybrid {
				t.Fatal("out-of-scope search returned metadata or passages")
			}
		}
		got := search(s, "", question, v, a.ID, b.ID)
		if got.total != 3 || len(got.hits) == 0 || got.hits[0].DocumentID != a.ID || got.hits[0].Seq != 2 || got.hits[0].Version != 1 {
			t.Fatalf("wrong scoped result: %+v", got)
		}
		if v.Encoder == "a" {
			if !got.hybrid || len(got.hits) != 2 || got.hits[1].Text != semantic || got.hits[1].Location != "Страница 1" {
				t.Fatalf("bad hybrid result: %+v", got)
			}
		} else if got.hybrid || len(got.hits) != 1 {
			t.Fatalf("bad lexical result: %+v", got)
		}
		miss := search(s, b.ID, "бухгалтерия", v)
		if miss.total != 1 || len(miss.hits) != 0 || miss.hybrid {
			t.Fatalf("no match is distinct from a missing document: %+v", miss)
		}
	}
	changed, err := s.save(ctx, "Обновлённый", "new", aiclient.Index{Encoder: "a", Chunks: []aiclient.Chunk{text("Новый регламент.", 1, 0)}}, a.ID, a.Version)
	if err != nil {
		t.Fatal(err)
	}
	got := search(s, a.ID, question, hybrid)
	if got.total != 1 || len(got.hits) != 1 || got.hits[0].Version != changed.Version || got.hits[0].Text != "Новый регламент." {
		t.Fatalf("stale result: %+v", got)
	}
	if got := search(s, a.ID, question, lexical); got.total != 1 || len(got.hits) != 0 {
		t.Fatal("old text remained indexed")
	}
}

// BenchmarkScopedSearch measures the storage layer and ranking together.
// Only run on a disposable migrated database. No external model is involved.
func BenchmarkScopedSearch(b *testing.B) {
	db := testdb.Open(b)
	owner, company := testdb.Company(b, db)
	ctx := b.Context()
	s := scope{db, owner, company}
	_, err := db.Exec(ctx, `
      WITH docs AS (
        INSERT INTO knowledge_documents (owner_id,company_id,title,fingerprint,encoder,chunk_count)
        SELECT $1,$2,'Document '||j,j,'model',160 FROM generate_series(1,20) j
        RETURNING id
      )
      INSERT INTO knowledge_chunks(document_id,seq,location,body,embedding)
      SELECT d.id,k,'p'||k,
         CASE WHEN k%13=0 THEN 'Склад проверяет возвраты.' ELSE 'Служба планирования.' END
         ||' '||k||repeat(' Заявка поступает на проверку менеджеру.',8),
         array_fill(0.01::real,ARRAY[384])
      FROM docs d CROSS JOIN generate_series(1,160) k`, owner, company)
	if err != nil {
		b.Fatal(err)
	}
	for _, kind := range []string{"lexical", "hybrid"} {
		b.Run(kind, func(b *testing.B) {
			vector := aiclient.Vector{Encoder: kind}
			if kind == "hybrid" {
				vector.Encoder = "model"
				vector.Values = make([]float32, 384)
				for i := range vector.Values {
					vector.Values[i] = .22
				}
			}
			b.ReportAllocs()
			for b.Loop() {
				result, err := s.search(b.Context(), "", "Склад проверяет возвраты?", vector)
				if err != nil {
					b.Fatal(err)
				}
				if result.total != 3200 || len(result.hits) != 6 || result.hybrid != (kind == "hybrid") {
					b.Fatal("unexpected search results")
				}
			}
		})
	}
}

func TestRussianLexemes(t *testing.T) {
	db := testdb.Open(t)
	owner, company := testdb.Company(t, db)
	s := scope{db, owner, company}
	const line = "Диспетчер назначает машину."
	doc, err := s.save(t.Context(), "График", "hash", aiclient.Index{Encoder: "lexical", Chunks: []aiclient.Chunk{
		{Part: aiclient.Part{Location: "§1", Text: line}},
	}}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	// назначает → назнача. A second pass through the dictionary loses the last vowel.
	for _, q := range []string{"назначает", "назначает | 'отмена' & !машину", "назначает: * (машину)"} {
		got, err := s.search(t.Context(), doc.ID, q, aiclient.Vector{})
		if err != nil || len(got.hits) != 1 || got.hits[0].Text != line {
			t.Fatalf("%q: hits=%v error=%v", q, got.hits, err)
		}
	}
}
