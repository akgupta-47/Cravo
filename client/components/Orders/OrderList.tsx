'use client';
import { ChevronRight } from 'lucide-react';
import Link from 'next/link';
import { useEffect, useState } from 'react';
import { Badge } from '@/components/ui/badge';
import { orders, rupees } from '@/lib/api';
import type { Order } from '@/types/Order';
import ProductImage from '../Products/ProductImage';

const BADGE: Record<Order['status'], string> = {
  BIDDING: 'bg-amber-100 text-amber-800',
  ACCEPTED: 'bg-blue-100 text-blue-800',
  PAID: 'bg-green-100 text-green-800',
  CANCELLED: 'bg-gray-100 text-gray-600',
};

const LABEL: Record<Order['status'], string> = {
  BIDDING: 'Waiting for bids',
  ACCEPTED: 'Awaiting payment',
  PAID: 'Paid',
  CANCELLED: 'Cancelled',
};

export default function OrderList() {
  const [list, setList] = useState<Order[] | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    orders<Order[]>('/orders/user').then(setList).catch((e) => setError(e.message));
  }, []);

  return (
    <>
      <h2 className="text-xl font-semibold text-gray-800">Orders</h2>
      {error && <p className="text-sm text-red-600">{error}</p>}
      {list?.length === 0 && (
        <p className="text-gray-500">
          No orders yet. <Link href="/" className="text-green-700 underline">Start shopping</Link>
        </p>
      )}
      <div className="space-y-4 overflow-y-auto">
        {list?.map((order) => (
          <Link
            key={order.id}
            href={`/orders/${order.id}`}
            className="bg-gray-50 hover:bg-gray-100 shadow-sm rounded-lg p-4 flex items-center gap-4"
          >
            <div className="flex -space-x-3">
              {order.items.slice(0, 3).map((i) => (
                <ProductImage
                  key={i.product_id}
                  name={i.product_name}
                  className="w-12 h-12 rounded-lg border-2 border-white"
                  size="text-2xl"
                />
              ))}
            </div>
            <div className="flex-1 min-w-0">
              <div className="flex items-center gap-2">
                <span className="font-medium text-gray-900">#{order.id.slice(0, 8)}</span>
                <Badge className={BADGE[order.status]}>{LABEL[order.status]}</Badge>
              </div>
              <p className="text-sm text-gray-500 truncate">
                {order.items.length} items · {new Date(order.created_at).toLocaleString('en-IN')}
                {order.shop_name ? ` · ${order.shop_name}` : ''}
              </p>
            </div>
            <span className="font-semibold tabular-nums">{rupees(order.total)}</span>
            <ChevronRight className="w-5 h-5 text-gray-400" />
          </Link>
        ))}
      </div>
    </>
  );
}
