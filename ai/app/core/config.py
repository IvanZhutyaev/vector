import os
from dataclasses import dataclass
from pathlib import Path

from dotenv import load_dotenv


@dataclass(frozen=True)
class Settings:
    port: int


def get_settings() -> Settings:
    _load_env_files()
    return Settings(port=int(os.getenv("AI_PORT", "8000")))


def _load_env_files() -> None:
    current = Path.cwd()
    for directory in (current, *current.parents):
        env_file = directory / ".env"
        if env_file.is_file():
            load_dotenv(env_file, override=False)
