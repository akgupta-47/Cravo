import enum

from database import Base
from sqlalchemy import TIMESTAMP, Column, Enum, Integer, String, func

""" <-
@Parent = []
@Description = Delivery tracking for a paid order. Orders themselves live in the
               Go order service; a track is created when the order service emits
               an `order.paid` event on Kafka.
@Table = track
-> """


class StatusEnum(enum.Enum):
    PLACED = "placed"  # paid, waiting for the shop
    ACCEPTED = "accepted"  # shop is packing
    OTW = "on_the_way"
    REACHED = "reached"
    DELIVERED = "delivered"
    FAILED = "failed"


# allowed forward transitions
NEXT_STATUS = {
    StatusEnum.PLACED: {StatusEnum.ACCEPTED, StatusEnum.FAILED},
    StatusEnum.ACCEPTED: {StatusEnum.OTW, StatusEnum.FAILED},
    StatusEnum.OTW: {StatusEnum.REACHED, StatusEnum.FAILED},
    StatusEnum.REACHED: {StatusEnum.DELIVERED, StatusEnum.FAILED},
    StatusEnum.DELIVERED: set(),
    StatusEnum.FAILED: set(),
}


class Track(Base):
    __tablename__ = "track"

    id = Column(String, primary_key=True, nullable=False)
    order_id = Column(String, nullable=False, unique=True, index=True)
    user_id = Column(String, nullable=False, index=True)
    shop_id = Column(String, nullable=False, index=True)
    status = Column(
        Enum(StatusEnum, values_callable=lambda e: [m.value for m in e], name="trackstatus"),
        nullable=False,
        default=StatusEnum.PLACED,
    )
    rider = Column(String, nullable=True)
    etam = Column(Integer, nullable=False, default=15)  # estimated minutes to arrival
    profile_id = Column(String, nullable=True)  # delivery address profile
    created_at = Column(TIMESTAMP(timezone=True), server_default=func.now())
    updated_at = Column(TIMESTAMP(timezone=True), server_default=func.now(), onupdate=func.now())
