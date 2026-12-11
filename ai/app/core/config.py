from pydantic_settings import BaseSettings, SettingsConfigDict

class Settings(BaseSettings):
    # По умолчанию порт 8000, как в README
    AI_PORT: int = 8000
    AI_HOST: str = "0.0.0.0"
    
    # Настройки GigaChat
    GIGACHAT_AUTH_KEY: str = ""
    GIGACHAT_SCOPE: str = "GIGACHAT_API_PERS"
    
    # Переключатель Mock-режима (1 - включен, 0 - выключен)
    USE_MOCK: int = 0

    # Читаем из корневого .env (так как запуск идет из корня проекта)
    model_config = SettingsConfigDict(env_file=".env", env_file_encoding="utf-8", extra="ignore")

settings = Settings()