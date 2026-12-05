"""Sample catalogue so a fresh `docker compose up` has something to sell.

Runs on startup when SEED_DATA=true and the products table is empty, or by
hand with `python seed.py`. Product ids are fixed so re-running is safe.
"""

import asyncio

from database import AsyncSessionLocal, init_db
from logger import logger
from models.Product import Product
from services import ProductService, SearchService

# (name, category, sub_type, price, unit, weight_kg, description)
PRODUCTS = [
    ("Toned Milk", "FOOD", "DAIRY", 28, 1, 0.5, "Fresh toned milk, 500 ml pouch"),
    ("Fresh Curd", "FOOD", "DAIRY", 35, 1, 0.4, "Thick set dahi, 400 g cup"),
    ("Salted Butter", "FOOD", "DAIRY", 58, 1, 0.1, "Pasteurised salted butter, 100 g"),
    ("Paneer Block", "FOOD", "DAIRY", 90, 1, 0.2, "Soft malai paneer, 200 g"),
    ("Brown Bread", "FOOD", "BAKERY", 50, 1, 0.4, "Whole wheat sandwich bread"),
    ("Pav Buns (6 pcs)", "FOOD", "BAKERY", 30, 6, 0.3, "Soft ladi pav for pav bhaji"),
    ("Chocolate Chip Cookies", "FOOD", "BAKERY", 45, 1, 0.15, "Crunchy cookies with dark chocolate chips"),
    ("Classic Salted Chips", "FOOD", "SNACKS", 20, 1, 0.05, "Potato chips, salted, 52 g"),
    ("Masala Peanuts", "FOOD", "SNACKS", 40, 1, 0.2, "Spicy coated peanuts"),
    ("Dark Chocolate Bar", "FOOD", "SNACKS", 100, 1, 0.1, "70% cocoa dark chocolate"),
    ("Instant Noodles (4 pack)", "FOOD", "SNACKS", 56, 4, 0.28, "Masala instant noodles"),
    ("Banana (6 pcs)", "FOOD", "FRUITS", 42, 6, 0.9, "Robusta bananas, ripe"),
    ("Shimla Apple", "FOOD", "FRUITS", 160, 4, 1.0, "Crisp red apples, 1 kg"),
    ("Alphonso Mango", "FOOD", "FRUITS", 350, 6, 1.2, "Ratnagiri alphonso, box of 6"),
    ("Tomato", "FOOD", "VEGETABLES", 30, 1, 0.5, "Farm fresh tomatoes, 500 g"),
    ("Onion", "FOOD", "VEGETABLES", 35, 1, 1.0, "Red onions, 1 kg"),
    ("Coriander Bunch", "FOOD", "VEGETABLES", 10, 1, 0.1, "Fresh dhaniya"),
    ("Cold Coffee", "FOOD", "BEVERAGES", 45, 1, 0.2, "Ready to drink cold coffee, 200 ml"),
    ("Masala Chai Tea Bags", "FOOD", "BEVERAGES", 120, 25, 0.05, "Spiced tea, 25 bags"),
    ("Orange Juice", "FOOD", "BEVERAGES", 110, 1, 1.0, "No added sugar, 1 L"),
    ("Toothpaste", "BASIC", "PERSONAL_CARE", 95, 1, 0.15, "Fluoride toothpaste, 150 g"),
    ("Hand Wash Refill", "BASIC", "PERSONAL_CARE", 99, 1, 0.75, "Germ protection hand wash"),
    ("Dishwash Gel", "BASIC", "HOUSEHOLD", 140, 1, 0.75, "Lemon dishwash gel, 750 ml"),
    ("Garbage Bags (30 pcs)", "BASIC", "HOUSEHOLD", 85, 30, 0.2, "Medium biodegradable bags"),
    ("A4 Notebook", "STATIONARY", "BASIC", 60, 1, 0.3, "Ruled notebook, 172 pages"),
    ("Gel Pens (5 pcs)", "STATIONARY", "BASIC", 50, 5, 0.05, "Blue gel pens"),
    ("AA Batteries (4 pcs)", "ELECTRICAL", "BASIC", 120, 4, 0.1, "Alkaline batteries"),
    ("LED Bulb 9W", "ELECTRICAL", "BASIC", 99, 1, 0.1, "Cool daylight B22 bulb"),
    ("USB-C Cable", "ELECTRONICS", "BASIC", 249, 1, 0.05, "1 m braided fast charging cable"),
    ("Teflon Tape", "PLUMBING", "BASIC", 25, 1, 0.02, "Thread seal tape for pipe fittings"),
]


def _product_id(i: int) -> str:
    # 22 chars like shortuuid, so it fits the Go order_items.product_id column
    return f"seedprod{i:014d}"


async def seed() -> int:
    await init_db()
    async with AsyncSessionLocal() as db:
        if await ProductService.count_products(db) > 0:
            logger.info("Products already present, skipping seed")
            return 0

        created = []
        for i, (name, cat, sub, price, unit, weight, desc) in enumerate(PRODUCTS, start=1):
            p = Product(
                id=_product_id(i),
                name=name,
                description=desc,
                category=cat,
                sub_type=sub,
                price=price,
                unit=unit,
                weight=weight,
                image=None,
                country_of_origin="India",
                fssai="10012345000123" if cat == "FOOD" else "NA",
                manufacturer="Cravo Sample Co.",
                manufacturer_address="Mumbai, Maharashtra",
                status="1",
            )
            db.add(p)
            created.append(p)
        await db.commit()

    for p in created:
        SearchService.index_product(p)
    logger.info(f"Seeded {len(created)} products")
    return len(created)


if __name__ == "__main__":
    asyncio.run(seed())
