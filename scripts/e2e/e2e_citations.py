"""Deterministic lexical retrieval benchmark. Use a disposable API without an LLM."""
import json
from pathlib import Path

from support import account, call


def evaluate():
    fixture = json.loads(Path(__file__).with_name("fixtures").joinpath("citations.json").read_text())
    owner = account()
    documents = fixture["documents"]
    indexed = {key: call("/knowledge", owner, doc, status=201) for key, doc in documents.items()}
    quotes = {}
    for key, doc in documents.items():
        for number, part in enumerate(doc["parts"], 1):
            quotes[key, number] = (indexed[key]["id"], indexed[key]["version"], part["location"], part["text"])

    count = conflicts = abstentions = 0
    cases = fixture["cases"]
    for i, case in enumerate(cases, 1):
        ids = [indexed[key]["id"] for key in case.get("scope", [])]
        payload = {"question": case["question"]}
        if len(ids) == 1:
            payload["document_id"] = ids[0]
        elif ids:
            payload["document_ids"] = ids
        reply = call("/knowledge/query", owner, payload)
        label = f"case {i}: {case['question']}"
        expected = {quotes[key, number] for key, number in case["expected"]}
        conflict = case.get("conflict", False)
        assert reply["search"] == "lexical", label
        assert reply["provider"] == ("extract" if expected else "none"), label
        assert reply.get("conflict", False) is conflict, label
        actual = []
        sources = reply.get("sources") or []
        for claim in reply["claims"]:
            ref = claim["source"]
            assert type(ref) is int and 1 <= ref <= len(sources), label
            source = sources[ref - 1]
            assert claim["text"] == source["text"], label
            actual.append((source["document_id"], source["version"], source["location"], claim["text"]))
        assert len(actual) == len(expected) and set(actual) == expected, label
        if not expected:
            assert not sources, label
        count += len(actual)
        conflicts += int(conflict)
        abstentions += int(not expected)
    assert (len(cases), count, conflicts, abstentions) == (10, 10, 2, 2), "unexpected benchmark size"
    print(f"Citation checks: {len(cases)} cases, {count} exact quotes, {conflicts} conflicts, {abstentions} abstentions")
    return len(cases), count, conflicts, abstentions


if __name__ == "__main__":
    evaluate()
