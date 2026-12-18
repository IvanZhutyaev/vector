"""Measure ranked passages and exact citations on a disposable, mock-only API."""
import csv
from pathlib import Path
import os

from support import account, call


def evaluate():
    if os.environ["VECTOR_API_URL"] != "http://127.0.0.1:5173/api/v1":
        raise SystemExit("Run against the loopback CI database only")
    with Path(__file__).with_name("fixtures").joinpath("retrieval.csv").open(encoding="utf-8") as file:
        rows = list(csv.DictReader(file, delimiter=";"))
    questions = ("actor", "timing", "object", "condition", "unanswerable")
    assert len({row[k] for row in rows for k in questions}) == 100
    owner = account()
    docs = {}
    for i, row in enumerate(rows):
        docs.setdefault(row["document"], []).append({"location": f"§ {i+1}", "text": row["quote"]})
    indexed = {title: call("/knowledge", owner, {"title": title, "parts": parts}, status=201)
               for title, parts in docs.items()}
    ranked, exact, abstained = [], 0, 0
    failures = []
    mode = os.getenv("VECTOR_RETRIEVAL_MODE", "lexical")
    for i, row in enumerate(rows):
        doc = indexed[row["document"]]
        expected = doc["id"], doc["version"], f"§ {i+1}", row["quote"]
        for key in questions:
            q = row[key]
            result = call("/knowledge/query", owner, {"question": q})
            assert result["provider"] in ("extract", "none"), "Mock-only test required"
            sources = [(s["document_id"], s["version"], s["location"], s["text"])
                       for s in result["sources"] or []]
            claims = result["claims"]
            if key == "unanswerable":
                abstained += int(not claims)
                if claims:
                    failures.append(q)
                continue
            assert result["search"] == mode, (q, result["search"])
            rank = sources.index(expected) + 1 if expected in sources else 0
            ranked.append(rank)
            if (len(claims) == 1 and claims[0]["text"] == row["quote"]
                    and 1 <= claims[0]["source"] <= len(sources)
                    and sources[claims[0]["source"]-1] == expected):
                exact += 1
            else:
                failures.append(q)
    recall = sum(0 < rank <= 5 for rank in ranked) / len(ranked)
    mrr = sum(1/rank for rank in ranked if rank) / len(ranked)
    print(f"{mode}: Recall@5={recall:.3f}, MRR@6={mrr:.3f}, exact={exact}/80, abstentions={abstained}/20")
    assert len(ranked) == 80 and recall >= .95 and mrr >= .9 and not failures, failures


if __name__ == "__main__":
    evaluate()
