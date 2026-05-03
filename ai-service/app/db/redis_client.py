import structlog
import redis.asyncio as aioredis

from app.core.config import settings

log = structlog.get_logger(__name__)


class RedisClientManager:
    def __init__(self):
        self._client: aioredis.Redis | None = None

    async def connect(self) -> None:
        self._client = aioredis.from_url(
            settings.redis_url,
            encoding="utf-8",
            decode_responses=True,
            max_connections=20,
            socket_connect_timeout=5,
            socket_timeout=3,
        )
        await self._client.ping()
        log.info("Redis connected")

    async def disconnect(self) -> None:
        if self._client:
            await self._client.aclose()

    @property
    def client(self) -> aioredis.Redis:
        if self._client is None:
            raise RuntimeError("Redis client not connected")
        return self._client


_manager: RedisClientManager | None = None


def get_redis_manager() -> RedisClientManager:
    global _manager
    if _manager is None:
        _manager = RedisClientManager()
    return _manager
