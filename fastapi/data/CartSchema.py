from datetime import datetime
from typing import List, Optional

from pydantic import BaseModel, Field


class CartItem(BaseModel):
    product_id: str
    product_name: str
    quantity: int
    price: float


class Fee(BaseModel):
    total: float = 0
    platform_fee: float = 0
    surge: float = 0
    delivery: float = 0
    tax: float = 0
    discount: float = 0
    final: float = 0


class Cart(BaseModel):
    user_id: str
    items: List[CartItem] = []
    fee: Fee = Fee()
    coupon: str = ""
    status: str = "active"
    created_at: Optional[datetime] = None
    updated_at: Optional[datetime] = None


class SetItem(BaseModel):
    """Set the quantity of one product. Quantity 0 removes it."""

    product_id: str
    quantity: int = Field(ge=0, le=50)


class ApplyCoupon(BaseModel):
    coupon: str = ""
