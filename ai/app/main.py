from fastapi import FastAPI

from app.core.config import get_settings

settings = get_settings()

app = FastAPI(
    title="Вектор AI Core",
    version="0.0.1",
    description="Внутренний AI-компонент. В каркасе доступна только проверка живости.",
)


@app.get("/health")
def health() -> dict[str, str]:
    return {"status": "ok", "service": "ai"}


if __name__ == "__main__":
    import uvicorn

    uvicorn.run(app, host="0.0.0.0", port=settings.port)
