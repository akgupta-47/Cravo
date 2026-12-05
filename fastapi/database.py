import os
from functools import lru_cache

import redis
from dotenv import load_dotenv
from elasticsearch import Elasticsearch
from sqlalchemy.ext.asyncio import AsyncSession, create_async_engine
from sqlalchemy.orm import declarative_base, sessionmaker
from sqlalchemy.pool import NullPool

load_dotenv()


def _database_url() -> str:
    """DATABASE_URL wins (used by tests); otherwise build it from POSTGRES_* vars."""
    if os.getenv("DATABASE_URL"):
        return os.environ["DATABASE_URL"]

    required = ["POSTGRES_USER", "POSTGRES_PASSWORD", "POSTGRES_HOST", "POSTGRES_PORT", "POSTGRES_DB"]
    missing = [v for v in required if not os.getenv(v)]
    if missing:
        raise ValueError(f"Missing required environment variables: {', '.join(missing)}")

    return (
        f"postgresql+asyncpg://{os.environ['POSTGRES_USER']}:{os.environ['POSTGRES_PASSWORD']}"
        f"@{os.environ['POSTGRES_HOST']}:{os.environ['POSTGRES_PORT']}/{os.environ['POSTGRES_DB']}"
    )


_url = _database_url()
async_engine = create_async_engine(
    _url,
    echo=os.getenv("SQL_ECHO") == "1",
    future=True,
    # sqlite (tests) must not share pooled connections across event loops
    **({"poolclass": NullPool} if _url.startswith("sqlite") else {}),
)

Base = declarative_base()

AsyncSessionLocal = sessionmaker(
    bind=async_engine,
    class_=AsyncSession,
    expire_on_commit=False,
)


async def init_db():
    """Create tables asynchronously."""
    # import models so they register on Base.metadata
    import models  # noqa: F401

    async with async_engine.begin() as conn:
        await conn.run_sync(Base.metadata.create_all)


async def get_db():
    """FastAPI dependency: one session per request, committed on success."""
    async with AsyncSessionLocal() as db:
        try:
            yield db
            await db.commit()
        except Exception:
            await db.rollback()
            raise


async def close_db():
    await async_engine.dispose()


# ---------- Elasticsearch / OpenSearch ----------

def search_engine() -> str:
    """"elasticsearch" (docker compose) or "opensearch" (AWS OpenSearch on Floci).

    The elasticsearch-py 8 client refuses to talk to OpenSearch, so each
    engine gets its own client.
    """
    return os.getenv("SEARCH_ENGINE", "elasticsearch").lower()


@lru_cache
def get_es():
    url = os.getenv("ELASTIC_SEARCH_SERVER", "http://localhost:9200")
    if search_engine() == "opensearch":
        from opensearchpy import OpenSearch

        return OpenSearch(hosts=[url], timeout=5)
    return Elasticsearch(url, request_timeout=5)


# ---------- Redis ----------

_redis_client = None


def get_redis():
    """Lazily create the Redis client so importing this module never needs Redis.

    Carts are stored as protobuf bytes, so responses must NOT be decoded to str.
    """
    global _redis_client
    if _redis_client is None:
        _redis_client = redis.Redis(
            host=os.getenv("REDIS_HOST", "localhost"),
            port=int(os.getenv("REDIS_PORT", 6379)),
            password=os.getenv("REDIS_PASSWORD") or None,
            decode_responses=False,
        )
    return _redis_client


def set_redis(client):
    """Used by tests to inject a fake Redis."""
    global _redis_client
    _redis_client = client
