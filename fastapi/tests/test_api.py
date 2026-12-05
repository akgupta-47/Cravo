import pytest
from conftest import as_user, make_token

from services import OrderEventsConsumer
from utils.Pricing import compute_fee

# ---------- basics / auth ----------


async def test_health_is_public(client):
    r = await client.get("/health")
    assert r.status_code == 200
    assert r.json()["status"] == "ok"


async def test_protected_route_needs_cookie(client):
    r = await client.get("/cart")
    assert r.status_code == 401
    assert r.json()["error"]["message"] == "No auth token provided."


async def test_bad_token_is_rejected(client):
    client.cookies.set("auth", "not-a-jwt")
    r = await client.get("/cart")
    assert r.status_code == 401


async def test_expired_token_is_rejected(client):
    client.cookies.set("auth", make_token(exp_in=-10))
    r = await client.get("/cart")
    assert r.status_code == 401
    assert "expired" in r.json()["error"]["message"].lower()


async def test_bearer_header_and_lowercase_claims_work(client):
    token = make_token(go_style=False)
    r = await client.get("/cart", headers={"Authorization": f"Bearer {token}"})
    assert r.status_code == 200


# ---------- products ----------


async def test_products_are_public_and_seeded(client):
    r = await client.get("/products")
    assert r.status_code == 200
    assert len(r.json()) == 30


async def test_filter_products_by_sub_type(client):
    r = await client.get("/products", params={"sub_type": "DAIRY"})
    names = {p["name"] for p in r.json()}
    assert "Salted Butter" in names
    assert all(p["sub_type"] == "DAIRY" for p in r.json())


async def test_search_falls_back_to_sql_when_es_is_down(client):
    r = await client.get("/products/search", params={"q": "choco"})
    assert r.status_code == 200
    names = {p["name"] for p in r.json()}
    assert {"Dark Chocolate Bar", "Chocolate Chip Cookies"} <= names


async def test_get_product_and_404(client):
    r = await client.get("/products/seedprod00000000000001")
    assert r.status_code == 200
    assert r.json()["name"] == "Toned Milk"
    r = await client.get("/products/nope")
    assert r.status_code == 404


NEW_PRODUCT = {
    "name": "Test Ghee",
    "country_of_origin": "India",
    "fssai": "1",
    "manufacturer": "x",
    "manufacturer_address": "y",
    "unit": 1,
    "price": 500,
    "weight": 1,
    "category": "FOOD",
    "sub_type": "DAIRY",
}


@pytest.mark.parametrize("user_type,expected", [(None, 401), ("USER", 403), ("VENDOR", 201)])
async def test_creating_products_needs_vendor_or_admin(client, user_type, expected):
    if user_type:
        as_user(client, "v1", user_type)
    r = await client.post("/products/new", json=NEW_PRODUCT)
    assert r.status_code == expected


async def test_update_product(client):
    as_user(client, "admin", "ADMIN")
    r = await client.put("/products/update/seedprod00000000000001", json={"price": 31})
    assert r.status_code == 200
    assert r.json()["price"] == 31


# ---------- pricing ----------


def test_fee_small_order_pays_delivery():
    fee = compute_fee(100)
    assert fee["delivery"] == 30
    assert fee["tax"] == 5
    assert fee["final"] == 100 + 5 + 30 + 5


def test_fee_free_delivery_and_coupons():
    assert compute_fee(200)["delivery"] == 0
    assert compute_fee(200, "CRAVO10")["discount"] == 20
    assert compute_fee(30, "WELCOME50")["discount"] == 30  # flat coupon never exceeds subtotal
    assert compute_fee(0)["final"] == 0


# ---------- cart (protobuf in redis) ----------


async def test_cart_uses_server_prices(client):
    as_user(client)
    r = await client.put("/cart/items", json={"product_id": "seedprod00000000000001", "quantity": 3})
    assert r.status_code == 200
    cart = r.json()
    assert cart["user_id"] == "user-1"
    assert cart["items"] == [
        {"product_id": "seedprod00000000000001", "product_name": "Toned Milk", "quantity": 3, "price": 28.0}
    ]
    assert cart["fee"]["total"] == 84
    assert cart["fee"]["delivery"] == 30

    # persisted
    again = (await client.get("/cart")).json()
    assert again["items"][0]["quantity"] == 3


async def test_cart_update_remove_and_isolation(client):
    as_user(client)
    await client.put("/cart/items", json={"product_id": "seedprod00000000000001", "quantity": 1})
    await client.put("/cart/items", json={"product_id": "seedprod00000000000014", "quantity": 1})
    r = await client.put("/cart/items", json={"product_id": "seedprod00000000000001", "quantity": 0})
    items = r.json()["items"]
    assert [i["product_id"] for i in items] == ["seedprod00000000000014"]
    assert r.json()["fee"]["delivery"] == 0  # mango box is above free delivery

    as_user(client, "someone-else")
    assert (await client.get("/cart")).json()["items"] == []


async def test_cart_rejects_unknown_product_and_bad_coupon(client):
    as_user(client)
    r = await client.put("/cart/items", json={"product_id": "nope", "quantity": 1})
    assert r.status_code == 404
    r = await client.put("/cart/coupon", json={"coupon": "FREE"})
    assert r.status_code == 400


async def test_coupon_and_clear(client):
    as_user(client)
    await client.put("/cart/items", json={"product_id": "seedprod00000000000014", "quantity": 1})
    r = await client.put("/cart/coupon", json={"coupon": "cravo10"})
    assert r.json()["fee"]["discount"] == 35
    assert (await client.delete("/cart")).status_code == 200
    assert (await client.get("/cart")).json()["items"] == []


# ---------- tracking ----------

PAID = {"type": "order.paid", "order_id": "ord-1", "user_id": "user-1", "shop_id": "shop-1", "eta_minutes": 25}


async def test_paid_event_opens_track_once(client):
    await OrderEventsConsumer.handle_event(PAID)
    await OrderEventsConsumer.handle_event(PAID)  # duplicate delivery
    await OrderEventsConsumer.handle_event({**PAID, "type": "order.created", "order_id": "ord-2"})

    as_user(client)
    r = await client.get("/track/ord-1")
    assert r.status_code == 200
    assert r.json()["status"] == "placed"
    assert r.json()["etam"] == 25
    assert (await client.get("/track/ord-2")).status_code == 404

    as_user(client, "shop-1", "VENDOR")
    assert len((await client.get("/track/shop")).json()) == 1


async def test_track_visibility(client):
    await OrderEventsConsumer.handle_event(PAID)
    as_user(client, "stranger")
    assert (await client.get("/track/ord-1")).status_code == 404


async def test_shop_moves_track_forward_only(client):
    await OrderEventsConsumer.handle_event(PAID)

    as_user(client, "other-shop", "VENDOR")
    assert (await client.patch("/track/ord-1", json={"status": "accepted"})).status_code == 404

    as_user(client, "user-1", "USER")
    assert (await client.patch("/track/ord-1", json={"status": "accepted"})).status_code == 403

    as_user(client, "shop-1", "VENDOR")
    r = await client.patch("/track/ord-1", json={"status": "delivered"})
    assert r.status_code == 409
    for s in ["accepted", "on_the_way", "reached", "delivered"]:
        r = await client.patch("/track/ord-1", json={"status": s})
        assert r.status_code == 200, r.text
    assert r.json()["status"] == "delivered"
