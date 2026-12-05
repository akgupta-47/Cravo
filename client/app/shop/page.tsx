'use client';
import { Clock, Gavel, Package, Radio, Truck } from 'lucide-react';
import { useCallback, useEffect, useState } from 'react';
import Header from '@/components/NavHeader/Header';
import { TRACK_STEPS } from '@/components/Orders/TrackingSteps';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { useLiveFeed } from '@/hooks/useLiveFeed';
import { useRequireUser } from '@/hooks/useRequireUser';
import { catalog, orders, rupees } from '@/lib/api';
import type { Bid, Order, OrderEvent, Track, TrackStatus } from '@/types/Order';

const timeAgo = (iso: string) => {
  const s = Math.max(0, Math.round((Date.now() - new Date(iso).getTime()) / 1000));
  return s < 60 ? `${s}s ago` : `${Math.round(s / 60)}m ago`;
};

function BidForm({ order, myBid, onBid }: { order: Order; myBid?: Bid; onBid: (b: Bid) => void }) {
  const [amount, setAmount] = useState(String(myBid?.amount ?? Math.floor(order.subtotal * 0.95)));
  const [eta, setEta] = useState(String(myBid?.eta_minutes ?? 20));
  const [distance, setDistance] = useState(String(myBid?.distance ?? 1.5));
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setError(null);
    try {
      onBid(
        await orders<Bid>(`/orders/${order.id}/bids`, {
          method: 'POST',
          json: { amount: Number(amount), eta_minutes: Number(eta), distance: Number(distance) },
        })
      );
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setBusy(false);
    }
  };

  return (
    <form onSubmit={submit} className="grid grid-cols-3 gap-2 items-end">
      <div className="space-y-1">
        <Label className="text-xs">Your price (₹)</Label>
        <Input type="number" min={1} max={order.subtotal} step="0.5" value={amount} onChange={(e) => setAmount(e.target.value)} />
      </div>
      <div className="space-y-1">
        <Label className="text-xs">ETA (min)</Label>
        <Input type="number" min={1} max={240} value={eta} onChange={(e) => setEta(e.target.value)} />
      </div>
      <div className="space-y-1">
        <Label className="text-xs">Distance (km)</Label>
        <Input type="number" min={0} step="0.1" value={distance} onChange={(e) => setDistance(e.target.value)} />
      </div>
      <Button type="submit" disabled={busy} className="col-span-3 bg-green-600 hover:bg-green-700">
        <Gavel className="w-4 h-4 mr-1" />
        {busy ? 'Sending…' : myBid ? 'Update bid' : 'Send bid'}
      </Button>
      {error && <p className="col-span-3 text-sm text-red-600">{error}</p>}
    </form>
  );
}

function OpenOrders() {
  const [open, setOpen] = useState<Order[] | null>(null);
  const [myBids, setMyBids] = useState<Record<string, Bid>>({});

  useEffect(() => {
    orders<Order[]>('/orders/open').then(setOpen).catch(() => setOpen([]));
  }, []);

  const live = useLiveFeed('/ws/shops', (evt: OrderEvent) => {
    if (evt.type === 'order.open' && evt.order) {
      setOpen((list) => [evt.order!, ...(list ?? []).filter((o) => o.id !== evt.order!.id)]);
    }
    if (evt.type === 'order.closed' && evt.order) {
      setOpen((list) => (list ?? []).filter((o) => o.id !== evt.order!.id));
    }
  });

  return (
    <section className="space-y-4">
      <div className="flex items-center justify-between">
        <h2 className="text-lg font-semibold">Orders open for bids</h2>
        <span className={`flex items-center gap-1 text-xs ${live ? 'text-green-700' : 'text-gray-400'}`}>
          <Radio className="w-3 h-3" /> {live ? 'live' : 'connecting…'}
        </span>
      </div>
      {open === null && <p className="text-sm text-gray-500">Loading…</p>}
      {open?.length === 0 && (
        <div className="bg-white rounded-xl border p-8 text-center text-gray-500">
          No open orders right now. New ones appear here instantly.
        </div>
      )}
      {open?.map((o) => (
        <div key={o.id} className="bg-white rounded-xl border p-5 space-y-3">
          <div className="flex items-start justify-between gap-4">
            <div>
              <p className="text-xs text-gray-500">
                #{o.id} · {timeAgo(o.created_at)}
              </p>
              <p className="text-sm text-gray-600 mt-1">{o.address}</p>
            </div>
            <div className="text-right">
              <p className="text-xs text-gray-500">Catalogue price</p>
              <p className="font-semibold">{rupees(o.subtotal)}</p>
            </div>
          </div>
          <ul className="text-sm text-gray-700 flex flex-wrap gap-2">
            {o.items.map((i) => (
              <li key={i.product_id} className="rounded-full bg-gray-100 px-3 py-1">
                {i.quantity} × {i.product_name}
              </li>
            ))}
          </ul>
          {myBids[o.id] && (
            <Badge variant="secondary">
              Your bid: {rupees(myBids[o.id].amount)} in {myBids[o.id].eta_minutes} min
            </Badge>
          )}
          <BidForm order={o} myBid={myBids[o.id]} onBid={(b) => setMyBids((m) => ({ ...m, [o.id]: b }))} />
        </div>
      ))}
    </section>
  );
}

function WonOrders() {
  const [won, setWon] = useState<Order[] | null>(null);
  const [tracks, setTracks] = useState<Record<string, Track>>({});
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async () => {
    const [o, t] = await Promise.all([
      orders<Order[]>('/orders/shop').catch(() => [] as Order[]),
      catalog<Track[]>('/track/shop').catch(() => [] as Track[]),
    ]);
    setWon(o);
    setTracks(Object.fromEntries(t.map((x) => [x.order_id, x])));
  }, []);

  useEffect(() => {
    load();
    const t = setInterval(load, 10000);
    return () => clearInterval(t);
  }, [load]);

  const advance = async (orderId: string, status: TrackStatus) => {
    setError(null);
    try {
      const t = await catalog<Track>(`/track/${orderId}`, { method: 'PATCH', json: { status } });
      setTracks((m) => ({ ...m, [orderId]: t }));
    } catch (e) {
      setError((e as Error).message);
    }
  };

  return (
    <section className="space-y-4">
      <h2 className="text-lg font-semibold">Orders you won</h2>
      {error && <p className="text-sm text-red-600">{error}</p>}
      {won?.length === 0 && <p className="text-sm text-gray-500">None yet. Win a bid and it shows up here.</p>}
      {won?.map((o) => {
        const t = tracks[o.id];
        const idx = t ? TRACK_STEPS.findIndex((s) => s.status === t.status) : -1;
        const next = idx >= 0 ? TRACK_STEPS[idx + 1] : undefined;
        return (
          <div key={o.id} className="bg-white rounded-xl border p-4 space-y-2">
            <div className="flex justify-between text-sm">
              <span className="font-medium">#{o.id}</span>
              <span className="font-semibold">{rupees(o.bid_amount ?? o.subtotal)}</span>
            </div>
            <p className="text-xs text-gray-500">{o.items.map((i) => `${i.quantity}× ${i.product_name}`).join(', ')}</p>
            <div className="flex items-center justify-between">
              {o.status === 'ACCEPTED' && (
                <span className="text-sm text-amber-700 flex items-center gap-1">
                  <Clock className="w-4 h-4" /> Waiting for customer to pay
                </span>
              )}
              {o.status === 'CANCELLED' && <span className="text-sm text-gray-400">Cancelled by customer</span>}
              {o.status === 'PAID' && !t && <span className="text-sm text-gray-500">Paid · opening tracking…</span>}
              {t && (
                <span className="text-sm text-green-700 flex items-center gap-1">
                  {t.status === 'delivered' ? <Package className="w-4 h-4" /> : <Truck className="w-4 h-4" />}
                  {TRACK_STEPS[idx]?.label ?? t.status}
                </span>
              )}
              {t && next && (
                <Button size="sm" onClick={() => advance(o.id, next.status)} className="bg-green-600 hover:bg-green-700">
                  Mark: {next.label}
                </Button>
              )}
            </div>
          </div>
        );
      })}
    </section>
  );
}

export default function ShopPage() {
  const user = useRequireUser('VENDOR');
  if (!user) return null;

  return (
    <div className="min-h-screen bg-gray-50">
      <Header showSearch={false} />
      <main className="max-w-6xl mx-auto px-4 py-8 space-y-2">
        <h1 className="text-2xl font-semibold text-gray-900">
          {user.first_name} {user.last_name}
        </h1>
        <p className="text-gray-500 mb-6">Bid on nearby orders. The lowest price usually wins, so does a fast ETA.</p>
        <div className="grid lg:grid-cols-5 gap-8">
          <div className="lg:col-span-3">
            <OpenOrders />
          </div>
          <div className="lg:col-span-2">
            <WonOrders />
          </div>
        </div>
      </main>
    </div>
  );
}
