# Cravo

Quick-commerce where **shops bid for your order**. You fill a cart from the
catalogue and place the order; shops nearby see it instantly and offer a
price and delivery time. You accept the bid you like, pay, and track the
delivery.

Built as a learning project, so it deliberately uses a different tool for
each job: Go and Python services, Postgres, MongoDB, Redis, Elasticsearch,
Kafka, protobuf, websockets, Next.js, Docker, Helm/Argo CD and Terraform.

## Architecture

```mermaid
flowchart LR
  UI[client<br/>Next.js :3000]

  subgraph auth[auth-service · Go :5001]
    A[signup / login / Google<br/>addresses]
  end
  subgraph catalog[fastapi-pg · FastAPI :8000]
    P[products + search]
    C[cart]
    T[delivery tracking]
  end
  subgraph orders[go-service · Go :8080]
    O[orders]
    B[bidding + websockets]
    PAY[payments]
  end

  UI -- cookie --> A & P & C & T & O
  UI <-. websocket .-> B
  A --> Mongo[(MongoDB)]
  P --> PG[(Postgres)]
  P --> ES[(Elasticsearch)]
  C --> R[(Redis<br/>protobuf carts)]
  O --> PG
  B --> R
  O -- GET/DELETE /cart --> C
  PAY --> Stripe((Stripe))
  A -- user.created --> K[[Kafka]]
  O -- order.* --> K
  K -- order.paid --> T
```

| Service | Folder | Stack | Owns |
|---|---|---|---|
| auth-service | `auth-server/` | Go, Fiber, MongoDB, sarama | users, sessions (JWT in an httpOnly `auth` cookie), addresses, Google sign in |
| fastapi-pg (catalog) | `fastapi/` | FastAPI, SQLAlchemy async, Postgres, Elasticsearch, Redis, protobuf, aiokafka | products + search, carts, feedback, delivery tracking |
| go-service (orders) | `golang/` | Go, Fiber, GORM, Redis pub/sub, websockets, Stripe, sarama | orders, bids, payments |
| cravo-ui | `client/` | Next.js 15, Redux Toolkit, Tailwind, shadcn/ui | storefront, checkout, live bids, shop dashboard |

**One login for everything.** The auth service signs a JWT (HS256) and sets
it as an httpOnly cookie on `localhost`. Cookies ignore ports, so the browser
sends it to all three services, and each one verifies it with the shared
`SECRET_KEY`. User types: `USER` (customer), `VENDOR` (shop), `RIDER`, `ADMIN`.

### The order flow

1. **Cart.** `PUT /cart/items` on the catalog service. The cart is stored in
   Redis as a protobuf `Cart` (`protobuf/cart.proto`); names, prices and fees
   are always read from the product table, so the client only chooses
   *what* and *how many*.
2. **Order.** `POST /orders` on the order service reads the cart from the
   catalog service (forwarding the user's cookie), snapshots it into an order
   with status `BIDDING`, clears the cart and publishes the order on Redis
   `orders:open`.
3. **Bids.** Every shop on the dashboard is subscribed to `/ws/shops` and sees
   the order appear. A shop posts a price (at most the catalogue price) and an
   ETA. Bids live in a Redis hash per order, one per shop, and are pushed to the
   customer over `/ws/orders/:id`.
4. **Accept.** The customer accepts one bid. In one transaction the order gets
   the shop, ETA and new total (bid + delivery + platform fee + tax), and every
   bid is written to Postgres as `ACCEPTED` or `REJECTED`.
5. **Pay.** With `STRIPE_SECRET_KEY` set, checkout opens Stripe Checkout and the
   payment is verified with Stripe on return. Without it, **mock mode** marks the
   order paid, so the whole flow works with no account.
6. **Track.** `order.paid` goes to Kafka; the catalog service consumes it and
   opens a delivery track that the shop moves forward:
   placed → accepted → on the way → reached → delivered.

## Run it

You need Docker (with Compose v2). Nothing else is required.

```bash
cd Docker
docker compose up --build      # or ./start.sh
```

Then open http://localhost:3000. The catalogue is seeded on first start.

To try the bidding, use two browser windows (one of them private):

1. Window A: **Sign up → I want to shop**, add a few items, check out with an address.
2. Window B: **Sign up → I run a shop**. The order appears on the shop dashboard. Send a bid.
3. Window A: the bid shows up live. Accept it, pay (mock), and watch the tracking.
4. Window B: under *Orders you won*, move the delivery forward.

Ports: client 3000, auth 5001, catalog 8000, orders 8080. Postgres, Redis and
Mongo are published on 5433, 6380 and 27018 so they don't clash with copies
installed on your machine. If any port is taken, set its variable in
`Docker/.env` (see `Docker/.env.example`), e.g. `POSTGRES_HOST_PORT=5434`.

**Testing alone?** Let simulated shops do the bidding:

```bash
python3 tools/shop_simulator.py                   # add --host <PUBLIC_HOST> if the stack runs elsewhere
```

It signs up three fake shops, bids on every new order a few seconds after it
appears (always below the catalogue price), and once you accept and pay, moves
the delivery to *delivered* one step every 10 seconds. Only needs Python 3.

Useful extras:

| | |
|---|---|
| API docs (catalog) | http://localhost:8000/docs |
| Kibana | `docker compose --profile ui up`, then http://localhost:5601 |
| Kafka from your machine | `localhost:29092` (topics `order.events`, `user.events`) |
| Coupons | `CRAVO10` (10% off), `WELCOME50` (₹50 off) |
| Reset all data | `docker compose down -v` |

Configuration: every variable in `docker-compose.yml` has a dev default. To
override (Stripe test key, Google OAuth, passwords), copy
`Docker/.env.example` to `Docker/.env`.

> **Upgrading an old checkout?** Earlier versions created different `orders`
> tables in the same Postgres database. Run `docker compose down -v` once so
> the services can create the new schema.

### Running on another machine (e.g. a home server)

Set the address your browser uses to reach it, then start as usual:

```bash
echo "PUBLIC_HOST=192.168.1.50" >> Docker/.env   # or homeserver.local, or a Tailscale name
cd Docker && docker compose up -d --build
```

The client, API URLs and CORS all follow `PUBLIC_HOST`. Open ports 3000,
5001, 8000 and 8080 to your LAN. Set a real `SECRET_KEY` and passwords in
`Docker/.env` too.

### Running a service on its own

Each service reads a `.env` in its folder (see `env_structure.txt`):

```bash
# catalog
cd fastapi && pip install -r requirements-dev.txt && fastapi dev main.py
# orders / auth
cd golang && go mod tidy && go run .
cd auth-server && go run .
# client
cd client && npm install && npm run dev
```

The infrastructure can still come from compose:
`docker compose up postgres redis mongodb elasticsearch kafka`.

## Tests and CI

```bash
cd fastapi && pytest                # 22 tests, sqlite + fakeredis, no services needed
cd golang && go test ./...          # bidding / pricing rules
cd client && npm run type-check && npm run build
```

GitHub Actions (`.github/workflows`):

- **Python / Go / Client**: lint, type-check, build and test on every PR
- **Compose integration test**: boots the full stack on PRs to `master` and
  runs the whole flow with curl (signup → cart → order → bid → accept → pay →
  tracking via Kafka)
- **Docker build & version**: on merge to `master`, bumps `VERSION` (label a PR
  `semver:minor` or `semver:major` to bump more), tags it and pushes one image
  per service. Needs `DOCKER_USERNAME` / `DOCKER_PASSWORD` secrets.

`protobuf/cart.proto` compiles into `fastapi/proto/` with `make compile`
(`protoc`, or `python -m grpc_tools.protoc`).

## Related repos

- [`cravo-helm`](https://github.com/akgupta-47/cravo-helm): Helm chart + Argo CD application
- [`Cravo-terraform`](https://github.com/akgupta-47/Cravo-terraform): Civo Kubernetes cluster with Traefik, cert-manager and Argo CD
