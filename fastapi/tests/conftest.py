import os
import sys
import time
from pathlib import Path

# Configure the app before anything imports it.
ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))
DB_FILE = ROOT / "tests" / "test.db"
os.environ["DATABASE_URL"] = f"sqlite+aiosqlite:///{DB_FILE}"
os.environ["SECRET_KEY"] = "test-secret"
os.environ["ELASTIC_SEARCH_SERVER"] = "http://127.0.0.1:1"  # unreachable -> Postgres fallback
os.environ.pop("KAFKA_BOOTSTRAP_SERVERS", None)
os.environ["SEED_DATA"] = "false"
os.environ["LOG_LEVEL"] = "WARNING"

import fakeredis  # noqa: E402
import jwt  # noqa: E402
import pytest  # noqa: E402
from httpx import ASGITransport, AsyncClient  # noqa: E402

import database  # noqa: E402
from main import app  # noqa: E402


def make_token(uid="user-1", user_type="USER", go_style=True, exp_in=3600):
    """Build a token the way the Go auth-server does (capitalised claim keys)."""
    claims = {
        "Email": f"{uid}@example.com",
        "First_name": "Test",
        "Last_name": "User",
        "Uid": uid,
        "User_type": user_type,
        "exp": int(time.time()) + exp_in,
    }
    if not go_style:
        claims = {k.lower(): v for k, v in claims.items()}
    return jwt.encode(claims, os.environ["SECRET_KEY"], algorithm="HS256")


@pytest.fixture(autouse=True)
async def fresh_state():
    if DB_FILE.exists():
        DB_FILE.unlink()
    database.set_redis(fakeredis.FakeRedis())
    await database.init_db()
    from seed import seed

    await seed()
    yield
    await database.async_engine.dispose()


@pytest.fixture
async def client():
    async with AsyncClient(transport=ASGITransport(app=app), base_url="http://test") as c:
        yield c


def as_user(client, uid="user-1", user_type="USER"):
    client.cookies.set("auth", make_token(uid, user_type))
    return client
