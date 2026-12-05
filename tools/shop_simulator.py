#!/usr/bin/env python3
"""Fake shopkeepers for trying Cravo on your own.

Creates a few VENDOR accounts, watches for orders that are open for bids,
and has each shop bid a random price (below the catalogue price) and ETA
after a short random delay, so bids trickle in live on the customer's
order page. When a shop wins and the order is paid, it moves the delivery
forward one step at a time until it is delivered.

Only needs Python 3 (standard library). Run it next to the stack:

    python3 tools/shop_simulator.py                      # stack on this machine
    python3 tools/shop_simulator.py --host 192.168.1.50  # stack on another machine
    python3 tools/shop_simulator.py --shops 5 --step 8   # 5 shops, delivery step every 8s

Stop with Ctrl+C.
"""

import argparse
import json
import random
import sys
import threading
import time
import urllib.error
import urllib.request

SHOPS = [
    ("Sharma", "Kirana"),
    ("Fresh", "Mart"),
    ("Gupta", "General Store"),
    ("Daily", "Needs"),
    ("Corner", "Bazaar"),
    ("Green", "Basket"),
]
TRACK_FLOW = ["placed", "accepted", "on_the_way", "reached", "delivered"]


class Api:
    def __init__(self, base, token=None):
        self.base = base
        self.token = token

    def call(self, method, path, body=None):
        data = json.dumps(body).encode() if body is not None else None
        req = urllib.request.Request(self.base + path, data=data, method=method)
        req.add_header("Content-Type", "application/json")
        if self.token:
            req.add_header("Cookie", f"auth={self.token}")
        try:
            with urllib.request.urlopen(req, timeout=10) as res:
                raw = res.read()
                cookie = res.headers.get("Set-Cookie", "")
                return res.status, (json.loads(raw) if raw else None), cookie
        except urllib.error.HTTPError as e:
            raw = e.read()
            try:
                return e.code, json.loads(raw), ""
            except ValueError:
                return e.code, raw.decode(errors="replace"), ""


def auth_token(set_cookie):
    for part in set_cookie.split(";"):
        part = part.strip()
        if part.startswith("auth="):
            return part[len("auth="):]
    return None


def log(shop, msg):
    print(f"{time.strftime('%H:%M:%S')}  [{shop}] {msg}", flush=True)


class Shop:
    def __init__(self, args, first, last, index):
        self.args = args
        self.name = f"{first} {last}"
        self.email = f"sim-shop-{index}@cravo.local"
        self.password = "simulator123"
        self.first, self.last = first, last
        self.token = None
        self.bid_on = set()
        self.lock = threading.Lock()

    def login(self):
        auth = Api(self.args.auth)
        status, body, cookie = auth.call("POST", "/users/login", {"email": self.email, "password": self.password})
        if status == 401:  # first run: create the account
            status, body, cookie = auth.call("POST", "/users/signup", {
                "first_name": self.first, "last_name": self.last, "email": self.email,
                "phone": "9000000000", "password": self.password, "user_type": "VENDOR",
            })
        self.token = auth_token(cookie)
        if status not in (200, 201) or not self.token:
            raise SystemExit(f"[{self.name}] could not log in ({status}): {body}")
        log(self.name, "ready")

    def orders(self):
        return Api(self.args.orders, self.token)

    def catalog(self):
        return Api(self.args.catalog, self.token)

    def bid_later(self, order):
        delay = random.uniform(self.args.min_delay, self.args.max_delay)
        time.sleep(delay)
        subtotal = order["subtotal"]
        amount = round(subtotal * random.uniform(0.82, 0.99) * 2) / 2  # nearest ₹0.50
        amount = max(1, min(amount, subtotal))
        eta = random.choice([8, 10, 12, 15, 18, 20, 25, 30])
        distance = round(random.uniform(0.3, 4.0), 1)
        status, body, _ = self.orders().call("POST", f"/orders/{order['id']}/bids",
                                             {"amount": amount, "eta_minutes": eta, "distance": distance})
        if status == 201:
            log(self.name, f"bid ₹{amount:g} / {eta} min on #{order['id'][:8]} (catalogue ₹{subtotal:g})")
        elif status != 409:  # 409 = order closed before we bid
            log(self.name, f"bid failed ({status}): {body}")

    def bid_on_new_orders(self):
        status, open_orders, _ = self.orders().call("GET", "/orders/open")
        if status == 401:  # token expired: log in again
            self.login()
            return
        if status != 200:
            return
        for o in open_orders:
            with self.lock:
                if o["id"] in self.bid_on:
                    continue
                self.bid_on.add(o["id"])
            threading.Thread(target=self.bid_later, args=(o,), daemon=True).start()

    def advance_deliveries(self):
        status, tracks, _ = self.catalog().call("GET", "/track/shop")
        if status != 200:
            return
        for t in tracks:
            if t["status"] not in TRACK_FLOW[:-1]:  # delivered / failed
                continue
            nxt = TRACK_FLOW[TRACK_FLOW.index(t["status"]) + 1]
            s, _, _ = self.catalog().call("PATCH", f"/track/{t['order_id']}", {"status": nxt})
            if s == 200:
                log(self.name, f"#{t['order_id'][:8]} -> {nxt}")

    def run(self, stop):
        last_step = 0.0
        while not stop.is_set():
            try:
                self.bid_on_new_orders()
                if time.time() - last_step >= self.args.step:
                    self.advance_deliveries()
                    last_step = time.time()
            except (urllib.error.URLError, OSError) as e:
                log(self.name, f"service unreachable: {e}")
            stop.wait(self.args.poll)


def main():
    p = argparse.ArgumentParser(description="Simulate shopkeepers bidding on Cravo orders.")
    p.add_argument("--host", default="localhost", help="machine running the stack (PUBLIC_HOST)")
    p.add_argument("--auth-port", type=int, default=5001)
    p.add_argument("--catalog-port", type=int, default=8000)
    p.add_argument("--orders-port", type=int, default=8080)
    p.add_argument("--shops", type=int, default=3, help=f"how many shops (max {len(SHOPS)})")
    p.add_argument("--min-delay", type=float, default=2, help="seconds before a shop bids, at least")
    p.add_argument("--max-delay", type=float, default=12, help="seconds before a shop bids, at most")
    p.add_argument("--step", type=float, default=10, help="seconds between delivery status changes")
    p.add_argument("--poll", type=float, default=2, help="seconds between checks for new orders")
    args = p.parse_args()

    args.auth = f"http://{args.host}:{args.auth_port}"
    args.catalog = f"http://{args.host}:{args.catalog_port}"
    args.orders = f"http://{args.host}:{args.orders_port}"

    shops = [Shop(args, first, last, i + 1) for i, (first, last) in enumerate(SHOPS[: max(1, args.shops)])]
    for s in shops:
        s.login()

    print(f"\n{len(shops)} shops watching {args.orders} for orders. Place one at "
          f"http://{args.host}:3000 and watch the bids arrive. Ctrl+C to stop.\n", flush=True)

    stop = threading.Event()
    threads = [threading.Thread(target=s.run, args=(stop,), daemon=True) for s in shops]
    for t in threads:
        t.start()
    try:
        while True:
            time.sleep(1)
    except KeyboardInterrupt:
        stop.set()
        print("\nstopped")
        sys.exit(0)


if __name__ == "__main__":
    main()
