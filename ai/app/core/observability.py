"""Log route templates and timings without reading request or response bodies."""
import json
import re
import time
from contextvars import ContextVar

from starlette.datastructures import Headers
from starlette.responses import JSONResponse
from starlette.types import ASGIApp, Message, Receive, Scope, Send

request_id = ContextVar("request_id", default="")


class RequestLog:
    def __init__(self, app: ASGIApp):
        self.app = app

    async def __call__(self, scope: Scope, receive: Receive, send: Send):
        if scope["type"] != "http":
            return await self.app(scope, receive, send)

        value = Headers(scope=scope).get("x-request-id", "")
        token = request_id.set(value if re.fullmatch(r"[A-Z2-7]{26,64}", value) else "")
        start = time.monotonic()
        status = None
        failure = None

        async def forward(message: Message):
            nonlocal status
            if message["type"] == "http.response.start":
                status = message["status"]
            await send(message)

        try:
            await self.app(scope, receive, forward)
        except Exception as exc:
            failure = type(exc).__name__
            if status is not None:
                # Close an interrupted stream without disclosing exception text.
                raise RuntimeError("AI response interrupted") from None
            await JSONResponse({"error": "internal_error"}, status_code=500)(scope, receive, forward)
        finally:
            route = getattr(scope.get("route"), "path", "unmatched")
            entry = dict(event="ai_request", request_id=request_id.get(), route=route,
                         status=status, error_type=failure,
                         duration_ms=round((time.monotonic() - start) * 1000, 1))
            request_id.reset(token)
            if route != "/health" or status != 200 or failure:
                print(json.dumps(entry), flush=True)
