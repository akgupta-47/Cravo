import os
from typing import Optional

import jwt
from fastapi import Depends, Request
from pydantic import BaseModel
from starlette.middleware.base import BaseHTTPMiddleware
from starlette.responses import JSONResponse
from starlette.status import HTTP_401_UNAUTHORIZED, HTTP_403_FORBIDDEN

from utils.AppError import AppError

AUTH_COOKIE = "auth"

# Paths anyone can hit. GET on /products is public so the storefront can be
# browsed before login.
PUBLIC_PATHS = {"/", "/health", "/docs", "/redoc", "/openapi.json"}
PUBLIC_GET_PREFIXES = ("/products",)


def secret_key() -> str:
    # read lazily so a .env loaded after import still works
    return os.getenv("SECRET_KEY", "")


class SignedDetails(BaseModel):
    """Claims issued by the Go auth-server (helpers/tokenHelper.go)."""

    email: str
    first_name: str
    last_name: str
    uid: str
    user_type: str
    exp: int


def validate_token(token: str) -> SignedDetails:
    payload = jwt.decode(token, secret_key(), algorithms=["HS256"])
    # the Go server serialises struct fields as Email / First_name / ...
    normalised = {k.lower(): v for k, v in payload.items()}
    return SignedDetails(**normalised)


def _is_public(request: Request) -> bool:
    path = request.url.path.rstrip("/") or "/"
    if request.method == "OPTIONS" or path in PUBLIC_PATHS:
        return True
    return request.method == "GET" and path.startswith(PUBLIC_GET_PREFIXES)


def _unauthorized(message: str) -> JSONResponse:
    return JSONResponse(
        status_code=HTTP_401_UNAUTHORIZED,
        content={
            "error": {
                "component": "Auth Middleware",
                "message": message,
                "exception": "No additional details",
            }
        },
    )


class AuthenticateMiddleware(BaseHTTPMiddleware):
    """Reads the `auth` cookie (or a Bearer header) and puts the user on request.state.

    Exceptions raised inside BaseHTTPMiddleware bypass FastAPI's exception
    handlers, so failures are returned as responses instead of raised.
    """

    async def dispatch(self, request: Request, call_next):
        request.state.user = None
        token = request.cookies.get(AUTH_COOKIE)
        if not token:
            header = request.headers.get("authorization", "")
            if header.lower().startswith("bearer "):
                token = header[7:]

        if token:
            try:
                request.state.user = validate_token(token)
            except jwt.ExpiredSignatureError:
                if not _is_public(request):
                    return _unauthorized("Token expired.")
            except (jwt.InvalidTokenError, ValueError) as e:
                if not _is_public(request):
                    return _unauthorized(f"Invalid token: {e}")

        if request.state.user is None and not _is_public(request):
            return _unauthorized("No auth token provided.")

        return await call_next(request)


# ---------- dependencies for routes ----------

def current_user(request: Request) -> SignedDetails:
    user: Optional[SignedDetails] = getattr(request.state, "user", None)
    if user is None:
        raise AppError(status_code=HTTP_401_UNAUTHORIZED, component="Auth", message="Login required")
    return user


def require_roles(*roles: str):
    def checker(user: SignedDetails = Depends(current_user)) -> SignedDetails:
        if user.user_type not in roles:
            raise AppError(
                status_code=HTTP_403_FORBIDDEN,
                component="Auth",
                message=f"Requires one of: {', '.join(roles)}",
            )
        return user

    return checker
