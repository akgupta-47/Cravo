'use client';
import { Home, MapPin, Plus } from 'lucide-react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useEffect, useState } from 'react';
import AddressForm from '@/components/Address/AddressForm';
import FeeBreakdown from '@/components/Cart/FeeBreakdown';
import Header from '@/components/NavHeader/Header';
import { Button } from '@/components/ui/button';
import { useRequireUser } from '@/hooks/useRequireUser';
import { auth, orders, rupees } from '@/lib/api';
import { useAppDispatch, useAppSelector } from '@/redux/store';
import { fetchCart } from '@/slice/cartSlice';
import type { Order } from '@/types/Order';
import { type Address, formatAddress } from '@/types/User';

export default function CheckoutPage() {
  const user = useRequireUser('USER');
  const router = useRouter();
  const dispatch = useAppDispatch();
  const cart = useAppSelector((s) => s.cart.cart);

  const [addresses, setAddresses] = useState<Address[] | null>(null);
  const [selected, setSelected] = useState<string | null>(null);
  const [adding, setAdding] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [placing, setPlacing] = useState(false);

  useEffect(() => {
    if (!user) return;
    auth<Address[]>('/api/v1/profile/me')
      .then((list) => {
        setAddresses(list);
        setSelected((list.find((a) => a.is_default) ?? list[0])?.id ?? null);
        setAdding(list.length === 0);
      })
      .catch(() => {
        setAddresses([]);
        setAdding(true);
      });
  }, [user]);

  if (!user) return null;

  const address = addresses?.find((a) => a.id === selected);

  const placeOrder = async () => {
    if (!address) return;
    setPlacing(true);
    setError(null);
    try {
      const order = await orders<Order>('/orders', {
        method: 'POST',
        json: { profile_id: address.id, address: `${address.name ?? ''} · ${formatAddress(address)}` },
      });
      dispatch(fetchCart());
      router.push(`/orders/${order.id}`);
    } catch (err) {
      setError((err as Error).message);
      setPlacing(false);
    }
  };

  const items = cart?.items ?? [];

  return (
    <div className="min-h-screen bg-gray-50">
      <Header showSearch={false} />
      <main className="max-w-5xl mx-auto px-4 py-8 grid md:grid-cols-5 gap-6">
        <section className="md:col-span-3 space-y-4">
          <h1 className="text-2xl font-semibold text-gray-900">Checkout</h1>

          <div className="bg-white rounded-xl border p-5 space-y-4">
            <h2 className="font-semibold flex items-center gap-2">
              <MapPin className="w-5 h-5 text-green-600" /> Deliver to
            </h2>

            {addresses === null && <p className="text-sm text-gray-500">Loading addresses…</p>}

            {addresses && addresses.length > 0 && (
              <div className="space-y-2">
                {addresses.map((a) => (
                  <label
                    key={a.id}
                    className={`flex gap-3 rounded-lg border p-3 cursor-pointer ${
                      selected === a.id ? 'border-green-600 bg-green-50' : 'hover:bg-gray-50'
                    }`}
                  >
                    <input type="radio" name="address" checked={selected === a.id} onChange={() => setSelected(a.id)} />
                    <div>
                      <div className="font-medium text-gray-900 flex items-center gap-2">
                        <Home className="w-4 h-4" /> {a.label} {a.name && <span className="text-gray-500 font-normal">· {a.name}</span>}
                      </div>
                      <p className="text-sm text-gray-600">{formatAddress(a)}</p>
                    </div>
                  </label>
                ))}
              </div>
            )}

            {adding ? (
              <AddressForm
                onSaved={(a) => {
                  setAddresses((list) => [...(list ?? []), a]);
                  setSelected(a.id);
                  setAdding(false);
                }}
                onCancel={addresses && addresses.length > 0 ? () => setAdding(false) : undefined}
              />
            ) : (
              <Button variant="outline" onClick={() => setAdding(true)}>
                <Plus className="w-4 h-4 mr-1" /> Add address
              </Button>
            )}
          </div>

          <div className="bg-white rounded-xl border p-5 space-y-2 text-sm text-gray-600">
            <h2 className="font-semibold text-gray-900">How it works</h2>
            <p>1. You place the order. Shops nearby see it instantly and send bids with a price and delivery time.</p>
            <p>2. You pick the bid you like. A shop can only match or beat the catalogue price.</p>
            <p>3. You pay, the shop packs it, and you track it here.</p>
          </div>
        </section>

        <aside className="md:col-span-2">
          <div className="bg-white rounded-xl border p-5 space-y-4 sticky top-24">
            <h2 className="font-semibold">Order summary</h2>
            {items.length === 0 ? (
              <p className="text-sm text-gray-500">
                Your cart is empty. <Link href="/" className="text-green-700 underline">Browse products</Link>
              </p>
            ) : (
              <>
                <ul className="text-sm space-y-1">
                  {items.map((i) => (
                    <li key={i.product_id} className="flex justify-between gap-2">
                      <span className="truncate">
                        {i.quantity} × {i.product_name}
                      </span>
                      <span className="tabular-nums">{rupees(i.price * i.quantity)}</span>
                    </li>
                  ))}
                </ul>
                {cart && <FeeBreakdown fee={cart.fee} />}
                {error && <p className="text-sm text-red-600">{error}</p>}
                <Button
                  disabled={!address || placing}
                  onClick={placeOrder}
                  className="w-full h-12 bg-green-600 hover:bg-green-700 text-base"
                >
                  {placing ? 'Placing order…' : 'Place order & ask shops to bid'}
                </Button>
              </>
            )}
          </div>
        </aside>
      </main>
    </div>
  );
}
