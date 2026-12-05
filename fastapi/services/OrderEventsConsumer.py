"""Consumes order events published by the Go order service.

Topic `order.events`, JSON values like:
    {"type": "order.paid", "order_id": "...", "user_id": "...",
     "shop_id": "...", "eta_minutes": 20, "profile_id": "..."}

Only `order.paid` matters here: it opens a delivery track. Runs as a
background task started in main.lifespan when KAFKA_BOOTSTRAP_SERVERS is set.
"""

import asyncio
import json
import os

from database import AsyncSessionLocal
from logger import logger
from services import TrackService as trackService

TOPIC = os.getenv("ORDER_EVENTS_TOPIC", "order.events")


async def handle_event(event: dict) -> None:
    if event.get("type") != "order.paid":
        return
    async with AsyncSessionLocal() as db:
        await trackService.create_track_for_paid_order(db, event)
        await db.commit()
    logger.info(f"Tracking opened for order {event.get('order_id')}")


async def run_consumer(stop: asyncio.Event) -> None:
    from aiokafka import AIOKafkaConsumer

    servers = os.environ["KAFKA_BOOTSTRAP_SERVERS"]
    while not stop.is_set():
        consumer = AIOKafkaConsumer(
            TOPIC,
            bootstrap_servers=servers,
            group_id="catalog-service",
            enable_auto_commit=True,
            auto_offset_reset="earliest",
            value_deserializer=lambda v: json.loads(v.decode("utf-8")),
        )
        try:
            await consumer.start()
            logger.info(f"Listening for {TOPIC} on {servers}")
            async for msg in consumer:
                try:
                    await handle_event(msg.value)
                except Exception as e:  # one bad message must not kill the loop
                    logger.error(f"Failed to handle order event {msg.value}: {e}")
                if stop.is_set():
                    break
        except Exception as e:
            logger.warning(f"Kafka consumer error, retrying in 5s: {e}")
            await asyncio.sleep(5)
        finally:
            await consumer.stop()
