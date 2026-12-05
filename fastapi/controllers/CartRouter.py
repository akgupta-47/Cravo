"""Cart service.

Carts live in Redis under `cart:<user_id>`, serialised with the protobuf
message in protobuf/cart.proto (compiled into proto/protobuf/cart_pb2.py by
`make compile`). The user always comes from the auth cookie, and names,
prices and fees are always taken from the product table on the server, so a
client can only choose *which* products and *how many*.
"""

from datetime import datetime, timezone

from data.CartSchema import ApplyCoupon, SetItem
from data.CartSchema import Cart as CartSchema
from database import get_db, get_redis
from middleware.authMiddleware import SignedDetails, current_user
from proto.protobuf.cart_pb2 import Cart
from services import ProductService as productService
from sqlalchemy.ext.asyncio import AsyncSession
from utils.AppError import AppError
from utils.ExceptionWrapper import handle_request
from utils.Pricing import COUPONS, compute_fee

from fastapi import APIRouter, Depends, Request

cart_router = APIRouter(prefix="/cart", tags=["Cart"])

CART_TTL_SECONDS = 7 * 24 * 3600


def _key(user_id: str) -> str:
    return f"cart:{user_id}"


def _now() -> str:
    return datetime.now(timezone.utc).isoformat()


def load_cart(user_id: str) -> Cart:
    raw = get_redis().get(_key(user_id))
    cart = Cart()
    if raw:
        cart.ParseFromString(raw if isinstance(raw, bytes) else raw.encode("latin-1"))
    else:
        cart.user_id = user_id
        cart.status = "active"
        cart.created_at = _now()
    return cart


def save_cart(cart: Cart) -> None:
    cart.updated_at = _now()
    ok = get_redis().set(_key(cart.user_id), cart.SerializeToString(), ex=CART_TTL_SECONDS)
    if not ok:
        raise AppError(status_code=500, component="Cart Service", message="Failed to save cart data to Redis")


def recalculate(cart: Cart) -> None:
    subtotal = sum(i.price * i.quantity for i in cart.items)
    fee = compute_fee(subtotal, cart.coupon, cart.fee.surge)
    for k, v in fee.items():
        setattr(cart.fee, k, v)


def to_schema(cart: Cart) -> CartSchema:
    return CartSchema.model_validate(
        {
            "user_id": cart.user_id,
            "items": [
                {
                    "product_id": i.product_id,
                    "product_name": i.product_name,
                    "quantity": i.quantity,
                    "price": i.price,
                }
                for i in cart.items
            ],
            "fee": {
                "total": cart.fee.total,
                "platform_fee": cart.fee.platform_fee,
                "surge": cart.fee.surge,
                "delivery": cart.fee.delivery,
                "tax": cart.fee.tax,
                "discount": cart.fee.discount,
                "final": cart.fee.final,
            },
            "coupon": cart.coupon,
            "status": cart.status,
            "created_at": datetime.fromisoformat(cart.created_at) if cart.created_at else None,
            "updated_at": datetime.fromisoformat(cart.updated_at) if cart.updated_at else None,
        }
    )


""" <-
@Router = /cart
@HttpMethod = GET
@Description = the logged in user's cart (empty cart if none yet)
-> """


@cart_router.get("")
@handle_request
async def get_cart(request: Request, user: SignedDetails = Depends(current_user)) -> CartSchema:
    return to_schema(load_cart(user.uid))


""" <-
@Router = /cart/items
@HttpMethod = PUT
@Description = set the quantity of one product (0 removes it)
-> """


@cart_router.put("/items")
@handle_request
async def set_item(
    request: Request,
    body: SetItem,
    user: SignedDetails = Depends(current_user),
    db: AsyncSession = Depends(get_db),
) -> CartSchema:
    cart = load_cart(user.uid)
    items = {i.product_id: (i.product_name, i.price, i.quantity) for i in cart.items}

    if body.quantity == 0:
        items.pop(body.product_id, None)
    else:
        product = await productService.get_product_by_id(db, body.product_id)
        if not product or product.status != productService.ACTIVE:
            raise AppError(status_code=404, component="Cart Service", message="Product not found")
        items[product.id] = (product.name, product.price, body.quantity)

    del cart.items[:]
    for product_id, (name, price, quantity) in items.items():
        item = cart.items.add()
        item.product_id = product_id
        item.product_name = name
        item.price = price
        item.quantity = quantity

    recalculate(cart)
    save_cart(cart)
    return to_schema(cart)


""" <-
@Router = /cart/coupon
@HttpMethod = PUT
@Description = apply or clear a coupon code
-> """


@cart_router.put("/coupon")
@handle_request
async def apply_coupon(
    request: Request, body: ApplyCoupon, user: SignedDetails = Depends(current_user)
) -> CartSchema:
    cart = load_cart(user.uid)
    code = body.coupon.strip().upper()
    if code and code not in COUPONS:
        raise AppError(status_code=400, component="Cart Service", message="Invalid coupon")
    cart.coupon = code
    recalculate(cart)
    save_cart(cart)
    return to_schema(cart)


""" <-
@Router = /cart
@HttpMethod = DELETE
@Description = empty the cart (the order service calls this after checkout)
-> """


@cart_router.delete("")
@handle_request
async def clear_cart(request: Request, user: SignedDetails = Depends(current_user)) -> dict:
    get_redis().delete(_key(user.uid))
    return {"message": "Cart cleared"}
