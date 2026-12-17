"""Внутренний контракт backend -> AI core.

Backend (internal/aiclient) ожидает:
  POST /internal/diagnostics/messages  -> {message, missing[], ready, source, demo}
  POST /internal/diagnostics/complete  -> {result, task_draft, source, demo}

result/task_draft должны соответствовать Go-моделям backend
(model.DiagnosticResult / model.TaskDraft) — см. app/schemas/internal.py.
"""

import json

from fastapi import APIRouter, Depends, Header, HTTPException
from fastapi.responses import StreamingResponse

from app.core import audit, copilot, discovery, knowledge, runtime
from app.core.diagnostics.dialogue import dialogue_prompt, dialogue_result
from app.core.diagnostics.reports import InvalidReport, complete_report
from app.core.diagnostics.stream import dialogue_events
from app.core.estimation import apply_estimate
from app.core.llm import ask_llm, stream_dialogue
from app.core.prompts import MATCH_EXPLAIN_PROMPT
from app.core.scenarios import SCENARIOS, Scenario
from app.core.usage import merge_usage
from app.schemas.internal import (
    InternalDiagnosticCompleteResponse,
    InternalDiagnosticMessageResponse,
    InternalDiagnosticRequest,
    MatchExplainRequest,
    MatchExplainResponse,
)


async def model_scope(x_vector_model: str = Header(default="auto")):
    if runtime.local_mode() and x_vector_model not in ("auto", runtime.SMALL, runtime.LARGE):
        raise HTTPException(400, "Invalid local model")
    token = runtime.requested.set(x_vector_model if runtime.local_mode() else "auto")
    try:
        yield
    finally:
        runtime.requested.reset(token)


internal_router = APIRouter(dependencies=[Depends(model_scope)])
internal_router.post("/internal/models")(runtime.catalog)


@internal_router.get("/internal/demo/scenarios")
def demo_scenarios() -> tuple[Scenario, ...]:
    return SCENARIOS


@internal_router.post("/internal/diagnostics/messages", response_model=InternalDiagnosticMessageResponse)
def internal_diagnostic_message(request: InternalDiagnosticRequest):
    return dialogue_result(request, *ask_llm(dialogue_prompt(request), "dialogue"))


def _dialogue_events(request: InternalDiagnosticRequest):
    yield from dialogue_events(request, stream_dialogue(dialogue_prompt(request)))


@internal_router.post("/internal/diagnostics/messages/stream")
def stream_message(request: InternalDiagnosticRequest):
    return StreamingResponse(
        (json.dumps(event) + "\n" for event in _dialogue_events(request)),
        media_type="application/x-ndjson",
    )


@internal_router.post("/internal/diagnostics/complete", response_model=InternalDiagnosticCompleteResponse)
def internal_diagnostic_complete(request: InternalDiagnosticRequest):
    try:
        return complete_report(request, ask_llm, apply_estimate)
    except InvalidReport as exc:
        raise HTTPException(503, "Could not validate diagnostic report") from exc


@internal_router.post("/internal/match-explain", response_model=MatchExplainResponse)
def internal_match_explain(request: MatchExplainRequest):
    prompt = MATCH_EXPLAIN_PROMPT.format(context=request.context)
    raw, source, usage = ask_llm(prompt, "match_explain")
    explanation = raw.strip() if isinstance(raw, str) else str(raw)
    return MatchExplainResponse(
        explanation=explanation,
        source=source,
        demo=source == "mock",
        usage=merge_usage(usage),
    )


# Only the API owns storage and resolves source access.

internal_router.post("/internal/knowledge/index")(knowledge.index_document)
internal_router.post("/internal/knowledge/query")(knowledge.query_vector)
internal_router.post("/internal/knowledge/answer")(knowledge.measured(knowledge.answer))
internal_router.post("/internal/knowledge/audit")(knowledge.measured(audit.review))
internal_router.post("/internal/knowledge/processes")(knowledge.measured(discovery.discover))
internal_router.post("/internal/copilot")(knowledge.measured(copilot.consult))
