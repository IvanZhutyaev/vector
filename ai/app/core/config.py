from typing import Literal
from pydantic import AliasChoices, Field, field_validator
from pydantic_settings import BaseSettings, SettingsConfigDict

class Settings(BaseSettings):
    APP_ENV: str = "development"
    AI_MODE: Literal["configured", "local"] = "configured"
    AI_PORT: int = 8000
    AI_HOST: str = "0.0.0.0"
    RAG_ENCODER_DIR: str = ""
    RAG_LLM_URL: str = ""
    RAG_LLM_MODEL: str = "qwen2.5"
    RAG_LLM_KEY: str = ""
    
    GIGACHAT_AUTH_KEY: str = ""
    GIGACHAT_CA_BUNDLE: str = ""
    GIGACHAT_SCOPE: str = "GIGACHAT_API_PERS"
    
    USE_MOCK: int = Field(
        default=1,  # по умолчанию мок включён
        validation_alias=AliasChoices("USE_MOCK", "AI_USE_MOCK"),
    )

    @field_validator("USE_MOCK", mode="before")
    @classmethod
    def parse_use_mock(cls, v):
        # Пустая строка или None → дефолт 1
        if v is None or v == "":
            return 1
        return int(v)

    model_config = SettingsConfigDict(
        env_file=".env", env_file_encoding="utf-8", extra="ignore"
    )

    def validate_release(self):
        if self.AI_MODE == "local" and not self.RAG_LLM_URL.strip():
            raise ValueError("AI_MODE=local requires RAG_LLM_URL")
        if self.APP_ENV != "production":
            return
        if self.AI_MODE != "configured" or self.USE_MOCK or self.RAG_LLM_URL or not self.GIGACHAT_AUTH_KEY.strip():
            raise ValueError("Production requires GigaChat with mocks and local generation disabled")
        if not self.RAG_ENCODER_DIR:
            raise ValueError("Production requires a local document encoder")


settings = Settings()
settings.validate_release()
