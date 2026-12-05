'use client';
import { Clock, Loader2, MapPin, Radio, Store, XCircle } from 'lucide-react';
import { useParams, useRouter, useSearchParams } from 'next/navigation';
import { Suspense, useCallback, useEffect, useRef, useState } from 'react';
import FeeBreakdown from '@/components/Cart/FeeBreakdown';
import Header from '@/components/NavHeader/Header';
import TrackingSteps from '@/components/Orders/TrackingSteps';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { useLiveFeed } from '@/hooks/useLiveFeed';
import { useRequireUser } from '@/hooks/useRequireUser';
import { ApiError, catalog, orders, rupees } from '@/lib/api';
import type { Bid, Order, OrderEvent, Track } from '@/types/Order';

const STATUS_COPY: Record<Order['status'], string> = {
  BIDDING: 'Waiting for bids',
  ACCEPTED: 'Bid accepted · awaiting payment',
  PAID: 'Paid',
  CANCELLED: 'Cancelled',
};

function OrderPage() {
  const user = useRequireUser();
  const { id } = useParams<{ id: string }>();
  const params = useSearchParams();
  const router = useRouter();

  const [order, setOrder] = useState<Order | null>(null);
  const [bids, setBids] = useState<Bid[]>([]);
  const [track, setTrack] = useState<Track | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState<string | null>(null);
  const confirmed = useRef(false);

  const load = useCallback(async () => {
    try {
      const res = await orders<{ order: Order; bids: Bid[] }>(`/orders/${id}`);
      setOrder(res.order);
      setBids(res.bids ?? []);
    } catch (e) {
      setError((e as Error).message);
    }
  }, [id]);

  useEffect(() => {
    if (user) load();
  }, [user, load]);

  // Back from Stripe (or mock checkout): confirm the payment once.
  useEffect(() => {
    const session = params.get('session_id');
    if (!user || !session || confirmed.current) return;
    confirmed.current = true;
    setBusy('pay');
    orders<Order>(`/orders/${id}/payment/confirm`, { method: 'POST', json: { session_id: session } })
      .then((o) => setOrder((prev) => ({ ...(prev ?? o), ...o })))
      .catch((e) => setError((e as Error).message))
      .finally(() => {
        setBusy(null);
        router.replace(`/orders/${id}`);
      });
  }, [params, user, id, router]);

  // Live bids and status changes.
  const live = useLiveFeed(
    user && order && order.status !== 'CANCELLED' ? `/ws/orders/${id}` : null,
    (evt: OrderEvent) => {
      if (evt.type === 'bid' && evt.bid) {
        const b = evt.bid;
        setBids((prev) =>
          [...prev.filter((x) => x.shop_id !== b.shop_id), b].sort(
            (x, y) => x.amount - y.amount || x.eta_minutes - y.eta_minutes
          )
        );
      }
      if (evt.type === 'status' && evt.order) {
        setOrder((prev) => (prev ? { ...prev, ...evt.order, items: prev.items } : evt.order!));
        if (evt.order.status !== 'BIDDING') load();
      }
    }
  );

  // Tracking lives in the catalog service; poll while the order is out.
  useEffect(() => {
    if (!order || order.status !== 'PAID') return;
    let stop = false;
    const tick = () =>
      catalog<Track>(`/track/${order.id}`)
        .then((t) => !stop && setTrack(t))
        .catch((e) => {
          if (!(e instanceof ApiError && e.status === 404)) console.warn(e);
        });
    tick();
    const t = setInterval(tick, 5000);
    return () => {
      stop = true;
      clearInterval(t);
    };
  }, [order]);

  if (!user) return null;

  const accept = async (bid: Bid) => {
    setBusy(bid.id);
    setError(null);
    try {
      setOrder(await orders<Order>(`/orders/${id}/bids/${bid.id}/accept`, { method: 'POST' }));
      load();
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(null);
    }
  };

  const pay = async () => {
    setBusy('pay');
    setError(null);
    try {
      const res = await orders<{ checkout_url: string; mode: string }>(`/orders/${id}/checkout`, { method: 'POST' });
      window.location.href = res.checkout_url;
    } catch (e) {
      setError((e as Error).message);
      setBusy(null);
    }
  };

  const cancel = async () => {
    setBusy('cancel');
    try {
      setOrder(await orders<Order>(`/orders/${id}/cancel`, { method: 'POST' }));
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(null);
    }
  };

  return (
    <div className="min-h-screen bg-gray-50">
      <Header showSearch={false} />
      <main className="max-w-5xl mx-auto px-4 py-8">
        {!order && !error && <p className="text-gray-500">Loading order…</p>}
        {error && <div className="mb-4 rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-700">{error}</div>}

        {order && (
          <div className="grid md:grid-cols-5 gap-6">
            <section className="md:col-span-3 space-y-4">
              <div className="flex items-center justify-between">
                <div>
                  <p className="text-sm text-gray-500">Order #{order.id}</p>
                  <h1 className="text-2xl font-semibold text-gray-900">{STATUS_COPY[order.status]}</h1>
                </div>
                {order.status !== 'CANCELLED' && order.status !== 'PAID' && (
                  <span className={`flex items-center gap-1 text-xs ${live ? 'text-green-700' : 'text-gray-400'}`}>
                    <Radio className="w-3 h-3" /> {live ? 'live' : 'connecting…'}
                  </span>
                )}
              </div>

              {order.status === 'BIDDING' && (
                <div className="bg-white rounded-xl border p-5 space-y-4">
                  <div className="flex items-center gap-3">
                    <Loader2 className="w-5 h-5 animate-spin text-green-600" />
                    <p className="text-gray-700">
                      Shops near you are looking at your order. Bids appear here as they come in.
                    </p>
                  </div>
                  {bids.length === 0 && (
                    <p className="text-sm text-gray-400">
                      No bids yet. (Testing alone? Sign up as a shop in a private window and open the Shop dashboard.)
                    </p>
                  )}
                  <ul className="space-y-3">
                    {bids.map((b, i) => (
                      <li key={b.id} className="flex items-center gap-4 rounded-lg border p-4">
                        <div className="w-10 h-10 rounded-full bg-green-50 flex items-center justify-center">
                          <Store className="w-5 h-5 text-green-700" />
                        </div>
                        <div className="flex-1">
                          <div className="font-medium text-gray-900 flex items-center gap-2">
                            {b.shop_name || 'Shop'}
                            {i === 0 && <Badge className="bg-green-600">Best price</Badge>}
                          </div>
                          <div className="text-sm text-gray-500 flex items-center gap-3">
                            <span className="flex items-center gap-1">
                              <Clock className="w-3.5 h-3.5" /> {b.eta_minutes} min
                            </span>
                            {b.distance > 0 && (
                              <span className="flex items-center gap-1">
                                <MapPin className="w-3.5 h-3.5" /> {b.distance} km
                              </span>
                            )}
                            {b.amount < order.subtotal && (
                              <span className="text-green-700">save {rupees(order.subtotal - b.amount)}</span>
                            )}
                          </div>
                        </div>
                        <div className="text-right">
                          <div className="text-lg font-semibold tabular-nums">{rupees(b.amount)}</div>
                          <Button
                            size="sm"
                            disabled={!!busy}
                            onClick={() => accept(b)}
                            className="mt-1 bg-green-600 hover:bg-green-700"
                          >
                            {busy === b.id ? 'Accepting…' : 'Accept'}
                          </Button>
                        </div>
                      </li>
                    ))}
                  </ul>
                </div>
              )}

              {order.status === 'ACCEPTED' && (
                <div className="bg-white rounded-xl border p-5 space-y-3">
                  <p className="text-gray-700">
                    <span className="font-medium">{order.shop_name}</span> will deliver in about{' '}
                    <span className="font-medium">{order.eta_minutes} minutes</span> once you pay.
                  </p>
                  <Button disabled={busy === 'pay'} onClick={pay} className="w-full h-12 bg-green-600 hover:bg-green-700 text-base">
                    {busy === 'pay' ? 'Opening payment…' : `Pay ${rupees(order.total)}`}
                  </Button>
                </div>
              )}

              {order.status === 'PAID' && (
                <div className="bg-white rounded-xl border p-5 space-y-4">
                  <div className="flex items-center justify-between">
                    <h2 className="font-semibold">Delivery from {order.shop_name}</h2>
                    {track && track.status !== 'delivered' && (
                      <span className="text-sm text-gray-500">~{track.etam} min</span>
                    )}
                  </div>
                  {track ? (
                    <TrackingSteps status={track.status} />
                  ) : (
                    <p className="text-sm text-gray-500">Setting up tracking…</p>
                  )}
                </div>
              )}

              {order.status === 'CANCELLED' && (
                <div className="bg-white rounded-xl border p-5 flex items-center gap-3 text-gray-600">
                  <XCircle className="w-5 h-5 text-red-500" /> This order was cancelled.
                </div>
              )}

              {(order.status === 'BIDDING' || order.status === 'ACCEPTED') && (
                <button onClick={cancel} disabled={!!busy} className="text-sm text-gray-500 hover:text-red-600">
                  Cancel order
                </button>
              )}
            </section>

            <aside className="md:col-span-2 space-y-4">
              <div className="bg-white rounded-xl border p-5 space-y-3">
                <h2 className="font-semibold">Items</h2>
                <ul className="text-sm space-y-1">
                  {order.items.map((i) => (
                    <li key={i.product_id} className="flex justify-between gap-2">
                      <span className="truncate">
                        {i.quantity} × {i.product_name}
                      </span>
                      <span className="tabular-nums text-gray-500">{rupees(i.price * i.quantity)}</span>
                    </li>
                  ))}
                </ul>
                <FeeBreakdown fee={order} grandTotal={order.total} />
              </div>
              <div className="bg-white rounded-xl border p-5 text-sm text-gray-600">
                <h2 className="font-semibold text-gray-900 mb-1">Delivery address</h2>
                {order.address}
              </div>
            </aside>
          </div>
        )}
      </main>
    </div>
  );
}

export default function Page() {
  return (
    <Suspense>
      <OrderPage />
    </Suspense>
  );
}
