from __future__ import annotations

import time
from collections import defaultdict, deque
from collections.abc import Awaitable, Callable

from fastapi import Request, Response
from starlette.middleware.base import BaseHTTPMiddleware

from .config import get_settings


class InMemoryRateLimitMiddleware(BaseHTTPMiddleware):
    def __init__(self, app):
        super().__init__(app)
        self.requests: dict[str, deque[float]] = defaultdict(deque)

    async def dispatch(self, request: Request, call_next: Callable[[Request], Awaitable[Response]]) -> Response:
        settings = get_settings()
        if settings.rate_limit_per_minute <= 0:
            return await call_next(request)

        client = request.client.host if request.client else "unknown"
        now = time.time()
        window = now - 60
        bucket = self.requests[client]
        while bucket and bucket[0] < window:
            bucket.popleft()
        if len(bucket) >= settings.rate_limit_per_minute:
            return Response("rate limit exceeded", status_code=429)
        bucket.append(now)
        return await call_next(request)
