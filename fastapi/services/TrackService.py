from typing import Optional

import shortuuid
from models.Track import Track as TrackModel
from sqlalchemy import select
from sqlalchemy.ext.asyncio import AsyncSession
from utils.DbExceptionHandler import handle_db_exceptions


@handle_db_exceptions("Track Service")
async def commit_new_track(db: AsyncSession, track: TrackModel) -> TrackModel:
    db.add(track)
    await db.flush()
    await db.refresh(track)
    return track


@handle_db_exceptions("Track Service")
async def get_track_by_id(db: AsyncSession, track_id: str) -> Optional[TrackModel]:
    result = await db.execute(select(TrackModel).filter(TrackModel.id == track_id))
    return result.scalars().first()


@handle_db_exceptions("Track Service")
async def get_track_by_order(db: AsyncSession, order_id: str) -> Optional[TrackModel]:
    result = await db.execute(select(TrackModel).filter(TrackModel.order_id == order_id))
    return result.scalars().first()


@handle_db_exceptions("Track Service")
async def list_tracks_for_shop(db: AsyncSession, shop_id: str):
    result = await db.execute(
        select(TrackModel).filter(TrackModel.shop_id == shop_id).order_by(TrackModel.created_at.desc())
    )
    return result.scalars().all()


async def create_track_for_paid_order(db: AsyncSession, event: dict) -> TrackModel:
    """Idempotent: Kafka may deliver the same event more than once."""
    existing = await get_track_by_order(db, event["order_id"])
    if existing:
        return existing
    track = TrackModel(
        id=shortuuid.uuid(),
        order_id=event["order_id"],
        user_id=event["user_id"],
        shop_id=event["shop_id"],
        etam=int(event.get("eta_minutes") or 15),
        profile_id=event.get("profile_id"),
    )
    return await commit_new_track(db, track)
