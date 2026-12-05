import asyncio
import os
from contextlib import asynccontextmanager

from controllers.CartRouter import cart_router
from controllers.FeedbackRouter import feedback_router
from controllers.ProductRouter import product_router
from controllers.TestRouter import test_router
from controllers.TrackRouter import track_router
from database import close_db, get_redis, init_db
from dotenv import load_dotenv
from logger import logger
from middleware.authMiddleware import AuthenticateMiddleware
from utils.AppError import AppError

from fastapi import FastAPI, HTTPException, Request
from fastapi.middleware.cors import CORSMiddleware
from fastapi.responses import JSONResponse

load_dotenv()


@asynccontextmanager
async def lifespan(app: FastAPI):
    """Startup: tables, search index, seed data, Kafka consumer."""
    await init_db()

    from services import SearchService

    SearchService.ensure_index()

    if os.getenv("SEED_DATA", "false").lower() == "true":
        from seed import seed

        await seed()

    stop = asyncio.Event()
    consumer_task = None
    if os.getenv("KAFKA_BOOTSTRAP_SERVERS"):
        from services.OrderEventsConsumer import run_consumer

        consumer_task = asyncio.create_task(run_consumer(stop))

    yield

    stop.set()
    if consumer_task:
        consumer_task.cancel()
    await close_db()


app = FastAPI(title="Cravo catalog service", lifespan=lifespan)

# Starlette runs the last-added middleware first: CORS must wrap auth so
# 401 responses still carry CORS headers for the browser.
app.add_middleware(AuthenticateMiddleware)
app.add_middleware(
    CORSMiddleware,
    allow_origins=[o.strip() for o in os.getenv("CORS_ORIGINS", "http://localhost:3000").split(",")],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

app.include_router(product_router)
app.include_router(cart_router)
app.include_router(track_router)
app.include_router(feedback_router)
app.include_router(test_router)


@app.exception_handler(AppError)
async def app_error_handler(request: Request, exc: AppError):
    return JSONResponse(status_code=exc.status_code, content={"error": exc.to_dict()})


@app.exception_handler(HTTPException)
async def http_exception_handler(request: Request, exc: HTTPException):
    app_error = AppError.from_http_exception(exc, component="API Gateway")
    return JSONResponse(status_code=app_error.status_code, content={"error": app_error.to_dict()})


@app.get("/")
def read_root():
    return {"service": "cravo-catalog", "docs": "/docs"}


@app.get("/health")
def health():
    status = {"status": "ok"}
    try:
        get_redis().ping()
        status["redis"] = "ok"
    except Exception as e:  # health should report, not crash
        logger.warning(f"redis health check failed: {e}")
        status["redis"] = "down"
    return status
