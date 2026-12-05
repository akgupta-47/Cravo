"""Cart fee rules. All amounts are in rupees.

Kept in one place so the Go order service gets the same numbers back from
GET /cart instead of computing its own.
"""

import os

PLATFORM_FEE = float(os.getenv("PLATFORM_FEE", 5))
DELIVERY_FEE = float(os.getenv("DELIVERY_FEE", 30))
FREE_DELIVERY_ABOVE = float(os.getenv("FREE_DELIVERY_ABOVE", 199))
TAX_RATE = float(os.getenv("TAX_RATE", 0.05))
COUPONS = {"CRAVO10": 0.10, "WELCOME50": 50.0}  # pct if < 1 else flat


def _r(x: float) -> float:
    return round(x + 1e-9, 2)


def compute_fee(subtotal: float, coupon: str = "", surge: float = 0.0) -> dict:
    if subtotal <= 0:
        return dict(total=0, platform_fee=0, surge=0, delivery=0, tax=0, discount=0, final=0)

    delivery = 0.0 if subtotal >= FREE_DELIVERY_ABOVE else DELIVERY_FEE
    rule = COUPONS.get((coupon or "").upper())
    discount = 0.0
    if rule is not None:
        discount = subtotal * rule if rule < 1 else min(rule, subtotal)
    tax = (subtotal - discount) * TAX_RATE
    final = subtotal - discount + tax + delivery + PLATFORM_FEE + surge

    return dict(
        total=_r(subtotal),
        platform_fee=_r(PLATFORM_FEE),
        surge=_r(surge),
        delivery=_r(delivery),
        tax=_r(tax),
        discount=_r(discount),
        final=_r(final),
    )
