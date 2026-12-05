from functools import wraps

from elasticsearch import ApiError, TransportError
from logger import logger
from utils.AppError import AppError

from fastapi import HTTPException


def handle_request(func):
    """Turn anything a route raises into an AppError for the global handler."""

    @wraps(func)
    async def wrapper(*args, **kwargs):
        component_name = func.__name__

        try:
            return await func(*args, **kwargs)
        except AppError as ae:
            logger.error(f"AppError in {component_name}: {ae.message}, Exception: {ae.exception}")
            raise
        except HTTPException as he:
            logger.error(f"HTTPException occurred: {he.detail}")
            raise AppError.from_http_exception(he, component=component_name)
        except (TransportError, ApiError) as e:
            logger.error(f"Elasticsearch error in {component_name}: {e}")
            raise AppError(
                status_code=502,
                component=component_name,
                message="Unexpected error occurred from elastic search",
                exception=e,
            )
        except Exception as e:
            logger.exception(f"Unexpected error in {component_name}: {e}")
            raise AppError(
                status_code=500,
                component=component_name,
                message="Unexpected error occurred",
                exception=e,
            )

    return wrapper
