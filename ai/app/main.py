from fastapi import FastAPI, Request
from fastapi.middleware.cors import CORSMiddleware
from fastapi.responses import JSONResponse
from slowapi.errors import RateLimitExceeded
from app.api.routes import router
from app.api.internal import internal_router
from app.core.config import settings
from app.core.limiter import limiter
import os
import uvicorn

if settings.APP_ENV == "production":
    # Warm up the same cached encoder instance used for document search.
    from app.core.knowledge import encode
    if not encode(["проверка"], "query")[0]:
        raise RuntimeError("Encoder unavailable")

app = FastAPI(
    title="Vector AI Core",
    description="Сервис AI-диагностики и матчинга",
    version="1.0.0",
    openapi_url=None if settings.APP_ENV == "production" else "/openapi.json",
)

# Rate limiting
app.state.limiter = limiter

@app.exception_handler(RateLimitExceeded)
async def rate_limit_handler(request: Request, exc: RateLimitExceeded):
    return JSONResponse(
        status_code=429,
        content={
            "error": "rate_limit_exceeded",
            "message": "Слишком много запросов. Попробуйте позже.",
        },
    )

# CORS.
# allow_origins=["*"] + allow_credentials=True — небезопасно и запрещено спецификацией.
# Для хакатона открываем *, но БЕЗ credentials (токенов через куки у нас нет).
app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=False,
    allow_methods=["GET", "POST", "OPTIONS"],
    allow_headers=["*"],
)

app.include_router(router, prefix="/api/v1")
app.include_router(internal_router)


@app.get("/")
def root():
    return {"service": "vector-ai", "docs": "/docs", "status": "ok"}


@app.get("/health")
def health_check():
    return {"status": "ok", "service": "ai-core"}


if __name__ == "__main__":
    # reload=True в Docker даёт лишний процесс-наблюдатель и может подвешивать контейнер.
    # Локальный hot-reload включается явно: AI_RELOAD=1 python -m app.main
    uvicorn.run(
        "app.main:app" if os.getenv("AI_RELOAD") == "1" else app,
        host=settings.AI_HOST,
        port=settings.AI_PORT,
        reload=os.getenv("AI_RELOAD") == "1",
    )