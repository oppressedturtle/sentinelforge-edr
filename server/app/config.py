from __future__ import annotations

from functools import lru_cache
from pathlib import Path

from pydantic import Field
from pydantic_settings import BaseSettings, SettingsConfigDict


class Settings(BaseSettings):
    model_config = SettingsConfigDict(env_file=".env", env_file_encoding="utf-8", extra="ignore")

    app_name: str = "SentinelForge EDR"
    environment: str = "development"
    database_url: str = "sqlite:///./database/sentinelforge.db"
    dashboard_username: str = "admin"
    dashboard_password: str = "change-me"
    dashboard_token: str = "dev-dashboard-token-change-me"
    default_enrollment_token: str = "CHANGE_ME"
    enrollment_tokens: str = Field(
        default="tenant-demo:CHANGE_ME",
        description="Comma-separated tenant:token pairs, for example tenant-demo:CHANGE_ME,company-a:abc123",
    )
    rate_limit_per_minute: int = 600
    cors_origins: str = "http://localhost:5173,http://127.0.0.1:5173"

    @property
    def sqlite_path(self) -> Path | None:
        prefix = "sqlite:///"
        if not self.database_url.startswith(prefix):
            return None
        return Path(self.database_url.removeprefix(prefix))

    def tenant_tokens(self) -> dict[str, str]:
        tokens: dict[str, str] = {}
        for item in self.enrollment_tokens.split(","):
            item = item.strip()
            if not item or ":" not in item:
                continue
            tenant_id, token = item.split(":", 1)
            tokens[tenant_id.strip()] = token.strip()
        return tokens

    def cors_origin_list(self) -> list[str]:
        return [origin.strip() for origin in self.cors_origins.split(",") if origin.strip()]


@lru_cache
def get_settings() -> Settings:
    return Settings()
