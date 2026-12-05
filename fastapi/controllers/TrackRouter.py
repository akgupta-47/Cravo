from typing import Optional

from database import get_db
from middleware.authMiddleware import SignedDetails, current_user, require_roles
from models.Track import NEXT_STATUS, StatusEnum
from models.Track import Track as TrackModel
from pydantic import BaseModel, ConfigDict
from services import TrackService as trackService
from sqlalchemy.ext.asyncio import AsyncSession
from utils.AppError import AppError
from utils.ExceptionWrapper import handle_request

from fastapi import APIRouter, Depends, Request

""" <-
@Controller = Track Controller
@Description = Delivery tracking. A track is created from the order service's
               `order.paid` Kafka event; the shop (VENDOR) or a RIDER moves it
               forward: placed -> accepted -> on_the_way -> reached -> delivered.
@Tags = [Track]
-> """
track_router = APIRouter(prefix="/track", tags=["Track"])


class TrackOut(BaseModel):
    model_config = ConfigDict(from_attributes=True)

    id: str
    order_id: str
    user_id: str
    shop_id: str
    status: StatusEnum
    rider: Optional[str] = None
    etam: int


class TrackUpdate(BaseModel):
    status: StatusEnum
    rider: Optional[str] = None
    etam: Optional[int] = None


def _can_view(user: SignedDetails, track: TrackModel) -> bool:
    return user.user_type in ("ADMIN", "RIDER") or user.uid in (track.user_id, track.shop_id)


@track_router.get("/shop")
@handle_request
async def tracks_for_my_shop(
    request: Request,
    user: SignedDetails = Depends(require_roles("VENDOR")),
    db: AsyncSession = Depends(get_db),
) -> list[TrackOut]:
    return [TrackOut.model_validate(t) for t in await trackService.list_tracks_for_shop(db, user.uid)]


@track_router.get("/{order_id}")
@handle_request
async def get_track(
    request: Request,
    order_id: str,
    user: SignedDetails = Depends(current_user),
    db: AsyncSession = Depends(get_db),
) -> TrackOut:
    track = await trackService.get_track_by_order(db, order_id)
    if not track or not _can_view(user, track):
        raise AppError(status_code=404, component="Track Service", message="No tracking for this order yet")
    return TrackOut.model_validate(track)


@track_router.patch("/{order_id}")
@handle_request
async def update_track(
    request: Request,
    order_id: str,
    body: TrackUpdate,
    user: SignedDetails = Depends(require_roles("VENDOR", "RIDER", "ADMIN")),
    db: AsyncSession = Depends(get_db),
) -> TrackOut:
    track = await trackService.get_track_by_order(db, order_id)
    if not track or (user.user_type == "VENDOR" and track.shop_id != user.uid):
        raise AppError(status_code=404, component="Track Service", message="Order not found")

    if body.status != track.status and body.status not in NEXT_STATUS[track.status]:
        raise AppError(
            status_code=409,
            component="Track Service",
            message=f"Cannot move from {track.status.value} to {body.status.value}",
        )

    track.status = body.status
    if body.rider is not None:
        track.rider = body.rider
    if body.etam is not None:
        track.etam = body.etam
    await db.flush()
    await db.refresh(track)
    return TrackOut.model_validate(track)
